package main

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/spf13/cobra"

	"blockpharma/client"
)

// settleDraw waits until the block that decides a lab draw can be read, then
// settles it. pending returns 0 when no draw is waiting.
func (s *session) settleDraw(cmd *cobra.Command, pending func(*client.Contracts) (uint64, error), draw sendFunc, retry string) error {
	ctx := cmd.Context()
	c, err := s.contracts(ctx)
	if err != nil {
		return err
	}
	hint := func(err error) error {
		return fmt.Errorf("the lab draw is not settled; run %q: %w", retry, client.Explain(err))
	}
	for {
		block, err := pending(c)
		if err != nil {
			return hint(err)
		}
		if block == 0 {
			return nil // settled by someone else
		}
		head, err := s.eth.BlockNumber(ctx)
		if err != nil {
			return hint(err)
		}
		if head > block {
			break
		}
		select {
		case <-ctx.Done():
			return hint(ctx.Err())
		case <-time.After(200 * time.Millisecond):
		}
	}
	if _, _, err := s.send(cmd, draw); err != nil {
		if block, readErr := pending(c); readErr == nil && block == 0 {
			return nil
		}
		return hint(err)
	}
	return nil
}

func retirementCmd(s *session) *cobra.Command {
	settle := func(cmd *cobra.Command, id uint32) error {
		pending := func(c *client.Contracts) (uint64, error) {
			r, err := c.SupplyChain.GetRetirement(&bind.CallOpts{Context: cmd.Context()}, id)
			if err != nil || r.Status != 1 {
				return 0, err
			}
			return r.DrawBlock, nil
		}
		return s.settleDraw(cmd, pending, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			return c.SupplyChain.DrawRetirementLab(o, id)
		}, "retirement draw "+strconv.FormatUint(uint64(id), 10))
	}
	const evidenceHelp = "private file explaining why; only a salted hash goes on the chain"

	var reason string
	request := &cobra.Command{
		Use: "request UNIT...", Short: "Ask for expired, recalled or destroyed units to be retired (holder's worker)", Args: cobra.RangeArgs(1, 100),
		Long: `Asks for units to be retired. A randomly drawn lab inspects them for a fee,
which is locked from your bond now and paid whatever the lab finds.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := parseHashes(args)
			if err != nil {
				return err
			}
			file, err := client.SealFile(reason)
			if err != nil {
				return err
			}
			c, r, err := s.send(cmd, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.SupplyChain.RequestRetirement(o, ids, file.Commitment)
			})
			if err != nil {
				return err
			}
			for _, l := range r.Logs {
				if ev, err := c.SupplyChain.ParseRetirementRequested(*l); err == nil {
					fmt.Fprintf(cmd.OutOrStdout(), "retirement: %d\n", ev.RetirementId)
					return settle(cmd, ev.RetirementId)
				}
			}
			return errors.New("retirement event missing from the receipt")
		},
	}
	request.Flags().StringVar(&reason, "evidence", "", evidenceHelp)
	_ = request.MarkFlagRequired("evidence")

	simple := func(use, short string, f func(c *client.Contracts, o *bind.TransactOpts, id uint32) (*types.Transaction, error)) *cobra.Command {
		return s.txCmd(use+" RETIREMENT", short, 1, func(args []string) (sendFunc, error) {
			id, err := parseRetirement(args[0])
			return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) { return f(c, o, id) }, err
		})
	}
	draw := simple("draw", "Settle a pending lab draw, if the command that started it was interrupted (anyone)", func(c *client.Contracts, o *bind.TransactOpts, id uint32) (*types.Transaction, error) {
		return c.SupplyChain.DrawRetirementLab(o, id)
	})
	reassign := simple("reassign", "Replace a lab that missed its deadline (anyone)", func(c *client.Contracts, o *bind.TransactOpts, id uint32) (*types.Transaction, error) {
		return c.SupplyChain.ReassignRetirementLab(o, id)
	})
	first := reassign.RunE
	reassign.RunE = func(cmd *cobra.Command, args []string) error {
		if err := first(cmd, args); err != nil {
			return err
		}
		id, err := parseRetirement(args[0])
		if err != nil {
			return err
		}
		return settle(cmd, id)
	}
	finalize := simple("finalize", "Release the bonds once the challenge window is over (anyone)", func(c *client.Contracts, o *bind.TransactOpts, id uint32) (*types.Transaction, error) {
		return c.SupplyChain.FinalizeRetirement(o, id)
	})

	var confirmed, rejected bool
	var finding string
	rule := s.txCmd("rule RETIREMENT", "Say whether the units are out of use (worker of the assigned lab)", 1, func(args []string) (sendFunc, error) {
		id, err := parseRetirement(args[0])
		if err != nil {
			return nil, err
		}
		if confirmed == rejected {
			return nil, errors.New("pass either --confirmed or --rejected")
		}
		file, err := client.SealFile(finding)
		return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			return c.SupplyChain.RuleRetirement(o, id, confirmed, file.Commitment)
		}, err
	})
	rule.Flags().BoolVar(&confirmed, "confirmed", false, "every unit is out of use")
	rule.Flags().BoolVar(&rejected, "rejected", false, "they are not; the units go back to stock")
	rule.Flags().StringVar(&finding, "report", "", "the lab's private report; only a salted hash goes on the chain")
	_ = rule.MarkFlagRequired("report")

	show := &cobra.Command{
		Use: "show RETIREMENT", Short: "Show a retirement request", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseRetirement(args[0])
			if err != nil {
				return err
			}
			c, err := s.contracts(cmd.Context())
			if err != nil {
				return err
			}
			r, err := c.SupplyChain.GetRetirement(&bind.CallOpts{Context: cmd.Context()}, id)
			if err != nil {
				return err
			}
			if r.Status == 0 {
				return errors.New("no such retirement request")
			}
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "retirement: %d\nstatus: %s\nrequested by: %d\nlab fee: %s\n", id, retirementStates.of(r.Status), r.OrgId, client.FormatAmount(r.Fee, c.TokenDecimals))
			if r.Lab != 0 {
				fmt.Fprintf(w, "lab: %d\n", r.Lab)
			}
			when := time.Unix(int64(r.Deadline), 0).UTC().Format(time.RFC3339)
			switch r.Status {
			case 2:
				fmt.Fprintf(w, "deadline: %s\n", when)
			case 3:
				fmt.Fprintf(w, "challenge window ends: %s\n", when)
			}
			for _, u := range r.UnitIds {
				fmt.Fprintf(w, "unit: %s\n", common.Hash(u))
			}
			return nil
		},
	}
	return group("retirement", "Retire expired, recalled or destroyed units", request, draw, rule, reassign, finalize, show)
}
