package main

import (
	"errors"
	"fmt"
	"math/big"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/spf13/cobra"

	"blockpharma/client"
)

// loadOrSeal commits to a private JSON record, or reuses an earlier commitment
// if the record has not changed since.
func loadOrSeal(path string) (client.SealedRecord, error) {
	var sealed client.SealedRecord
	raw, err := os.ReadFile(path)
	if err != nil {
		return sealed, err
	}
	side := path + ".sealed.json"
	if err := client.ReadJSON(side, &sealed); err == nil {
		sealed.Record = raw
		if err := sealed.Check(); err != nil {
			return sealed, fmt.Errorf("%s has changed since %s was written: %w", path, side, err)
		}
		return sealed, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return sealed, err
	}
	if sealed, err = client.Seal(raw); err != nil {
		return sealed, err
	}
	return sealed, client.WritePrivate(side, sealed)
}

func reportCmd(s *session) *cobra.Command {
	printCase := func(cmd *cobra.Command, c *client.Contracts, r *types.Receipt) error {
		for _, l := range r.Logs {
			if ev, err := c.Reports.ParseReported(*l); err == nil {
				fmt.Fprintf(cmd.OutOrStdout(), "case: %s\naccused: %d\nstake: %s\n", ev.CaseId, ev.Accused, client.FormatAmount(ev.Stake, c.TokenDecimals))
				return nil
			}
		}
		return errors.New("report event missing from the receipt")
	}
	const evidenceHelp = "private evidence file; only a salted hash goes on the chain"

	// settle waits for a pending lab draw to become readable and settles it.
	settle := func(cmd *cobra.Command, id *big.Int) error {
		pending := func(c *client.Contracts) (uint64, error) {
			cs, err := c.Reports.GetCase(&bind.CallOpts{Context: cmd.Context()}, id)
			return cs.DrawBlock, err
		}
		return s.settleDraw(cmd, pending, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			return c.Reports.DrawLab(o, id)
		}, "report draw "+id.String())
	}

	var kind, unitEvidence string
	var accused uint32
	unit := &cobra.Command{
		Use: "unit UNIT", Short: "Stake a claim that a unit was tampered with or is missing", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseHash(args[0])
			if err != nil {
				return err
			}
			var k uint8
			switch kind {
			case caseKinds[0]:
			case caseKinds[1]:
				k = 1
			default:
				return fmt.Errorf("--kind must be %q or %q", caseKinds[0], caseKinds[1])
			}
			file, err := client.SealFile(unitEvidence)
			if err != nil {
				return err
			}
			c, r, err := s.send(cmd, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.Reports.ReportUnit(o, k, id, accused, file.Commitment)
			})
			if err != nil {
				return err
			}
			if err := printCase(cmd, c, r); err != nil {
				return err
			}
			for _, l := range r.Logs {
				if ev, err := c.Reports.ParseDrawRequested(*l); err == nil {
					return settle(cmd, ev.CaseId)
				}
			}
			return nil
		},
	}
	unit.Flags().StringVar(&kind, "kind", "tampering", "tampering or missing")
	unit.Flags().Uint32Var(&accused, "accused", 0, "an earlier handler to accuse instead of the last company that signed (goes straight to a lab)")
	unit.Flags().StringVar(&unitEvidence, "evidence", "", evidenceHelp)
	_ = unit.MarkFlagRequired("evidence")

	var volumeEvidence string
	volume := &cobra.Command{
		Use: "volume ORG", Short: "Stake a claim that a company moves or prescribes abnormal volume", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseOrg(args[0])
			if err != nil {
				return err
			}
			file, err := client.SealFile(volumeEvidence)
			if err != nil {
				return err
			}
			c, r, err := s.send(cmd, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.Reports.ReportVolume(o, id, file.Commitment)
			})
			if err != nil {
				return err
			}
			return printCase(cmd, c, r)
		},
	}
	volume.Flags().StringVar(&volumeEvidence, "evidence", "", evidenceHelp)
	_ = volume.MarkFlagRequired("evidence")

	simple := func(use, short string, f func(c *client.Contracts, o *bind.TransactOpts, id *big.Int) (*types.Transaction, error)) *cobra.Command {
		return s.txCmd(use+" CASE", short, 1, func(args []string) (sendFunc, error) {
			id, err := parseCase(args[0])
			return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) { return f(c, o, id) }, err
		})
	}
	// Some steps start a lab draw, which a second transaction settles.
	thenDraw := func(cmd *cobra.Command) *cobra.Command {
		first := cmd.RunE
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			if err := first(cmd, args); err != nil {
				return err
			}
			id, err := parseCase(args[0])
			if err != nil {
				return err
			}
			return settle(cmd, id)
		}
		return cmd
	}
	draw := simple("draw", "Settle a pending lab draw, if the command that started it was interrupted (anyone)", func(c *client.Contracts, o *bind.TransactOpts, id *big.Int) (*types.Transaction, error) {
		return c.Reports.DrawLab(o, id)
	})
	contest := thenDraw(simple("contest", "Contest a claim and send it to a lab (the accused)", func(c *client.Contracts, o *bind.TransactOpts, id *big.Int) (*types.Transaction, error) {
		return c.Reports.Contest(o, id)
	}))
	concede := simple("concede", "Accept a claim (admin of the accused)", func(c *client.Contracts, o *bind.TransactOpts, id *big.Int) (*types.Transaction, error) {
		return c.Reports.Concede(o, id)
	})
	closeCase := simple("close", "Close a claim nobody contested in time (anyone)", func(c *client.Contracts, o *bind.TransactOpts, id *big.Int) (*types.Transaction, error) {
		return c.Reports.CloseUncontested(o, id)
	})
	reassign := thenDraw(simple("reassign", "Move a case on when its lab missed the deadline (anyone)", func(c *client.Contracts, o *bind.TransactOpts, id *big.Int) (*types.Transaction, error) {
		return c.Reports.ReassignLab(o, id)
	}))

	var upheld, rejected bool
	var atFault uint32
	var ruling string
	rule := &cobra.Command{
		Use: "rule CASE", Short: "Rule on a contested claim (worker of the assigned lab)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseCase(args[0])
			if err != nil {
				return err
			}
			if upheld == rejected {
				return errors.New("pass either --upheld or --rejected")
			}
			if upheld != (atFault != 0) {
				return errors.New("--at-fault goes with --upheld")
			}
			file, err := client.SealFile(ruling)
			if err != nil {
				return err
			}
			_, _, err = s.send(cmd, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.Reports.Rule(o, id, upheld, atFault, file.Commitment)
			})
			return err
		},
	}
	rule.Flags().BoolVar(&upheld, "upheld", false, "the claim holds")
	rule.Flags().BoolVar(&rejected, "rejected", false, "the claim is false")
	rule.Flags().Uint32Var(&atFault, "at-fault", 0, "company responsible, with --upheld")
	rule.Flags().StringVar(&ruling, "report", "", "the lab's private report; only a salted hash goes on the chain")
	_ = rule.MarkFlagRequired("report")

	show := &cobra.Command{
		Use: "show CASE", Short: "Show a case", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseCase(args[0])
			if err != nil {
				return err
			}
			c, err := s.contracts(cmd.Context())
			if err != nil {
				return err
			}
			cs, err := c.Reports.GetCase(&bind.CallOpts{Context: cmd.Context()}, id)
			if err != nil {
				return err
			}
			if cs.Status == 0 {
				return errors.New("no such case")
			}
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "case: %s\nclaim: %s\nstatus: %s\nreporter: %d\naccused: %d\n", id, caseKinds.of(cs.Kind), caseStates.of(cs.Status), cs.Reporter, cs.Accused)
			if cs.UnitId != [32]byte{} {
				fmt.Fprintf(w, "unit: %s\n", common.Hash(cs.UnitId))
			}
			fmt.Fprintf(w, "stake: %s\n", client.FormatAmount(cs.Stake, c.TokenDecimals))
			switch cs.Status {
			case 1, 2:
				if cs.DrawBlock != 0 {
					fmt.Fprintf(w, "lab: waiting for the draw (block %d)\n", cs.DrawBlock)
					return nil
				}
				if cs.Status == 2 {
					fmt.Fprintf(w, "lab: %d (attempt %d)\n", cs.Lab, cs.LabAttempts)
				}
				fmt.Fprintf(w, "deadline: %s\n", time.Unix(int64(cs.Deadline), 0).UTC().Format(time.RFC3339))
			case 3:
				fmt.Fprintf(w, "at fault: %d\npenalty: %s\n", cs.AtFault, client.FormatAmount(cs.Penalty, c.TokenDecimals))
			case 4:
				fmt.Fprintf(w, "stake lost: %s\n", client.FormatAmount(cs.Penalty, c.TokenDecimals))
			}
			return nil
		},
	}
	return group("report", "Reports, stakes and rulings", unit, volume, contest, draw, concede, closeCase, rule, reassign, show)
}
