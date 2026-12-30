package main

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/spf13/cobra"

	"blockpharma/client"
	b "blockpharma/contracts/bindings"
)

func unitCmd(s *session) *cobra.Command {
	var ndc string
	var doses uint32
	commission := &cobra.Command{
		Use: "commission SERIAL...", Short: "Register new units (manufacturer worker)", Args: cobra.RangeArgs(1, 100),
		RunE: func(cmd *cobra.Command, args []string) error {
			serials := make([][32]byte, len(args))
			for i, a := range args {
				serials[i] = client.SerialHash(a)
			}
			c, receipt, err := s.send(cmd, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.SupplyChain.Commission(o, client.ProductID(ndc), doses, serials)
			})
			if err != nil {
				return err
			}
			i := 0
			for _, l := range receipt.Logs {
				if ev, err := c.SupplyChain.ParseUnitCommissioned(*l); err == nil {
					fmt.Fprintf(cmd.OutOrStdout(), "unit: %s serial %s\n", common.Hash(ev.UnitId), args[i])
					i++
				}
			}
			return nil
		},
	}
	commission.Flags().StringVar(&ndc, "ndc", "", "National Drug Code of the product")
	commission.Flags().Uint32Var(&doses, "doses", 0, "doses per unit")
	_ = commission.MarkFlagRequired("ndc")
	_ = commission.MarkFlagRequired("doses")

	var to uint32
	var maxSurcharge string
	ship := &cobra.Command{
		Use: "sign-out UNIT...", Short: "Sign units out to another company (sender's worker)", Args: cobra.RangeArgs(1, 100),
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := parseHashes(args)
			if err != nil {
				return err
			}
			_, _, err = s.send(cmd, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				limit, err := client.ParseAmount(maxSurcharge, c.TokenDecimals)
				if err != nil {
					return nil, err
				}
				return c.SupplyChain.SignOut(o, ids, to, limit)
			})
			return err
		},
	}
	ship.Flags().Uint32Var(&to, "to", 0, "receiving company ID")
	ship.Flags().StringVar(&maxSurcharge, "max-surcharge", "0", "largest extra lock per unit you accept if the pharmacy is above its expected level")
	_ = ship.MarkFlagRequired("to")

	batch := func(use, short string, f func(c *client.Contracts, o *bind.TransactOpts, ids [][32]byte) (*types.Transaction, error)) *cobra.Command {
		return &cobra.Command{Use: use + " UNIT...", Short: short, Args: cobra.RangeArgs(1, 100), RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := parseHashes(args)
			if err != nil {
				return err
			}
			_, _, err = s.send(cmd, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) { return f(c, o, ids) })
			return err
		}}
	}
	receive := batch("sign-in", "Sign for received units. Check them first: liability moves to you", func(c *client.Contracts, o *bind.TransactOpts, ids [][32]byte) (*types.Transaction, error) {
		return c.SupplyChain.SignIn(o, ids)
	})
	end := batch("end-handoff", "Refuse or recall a shipment nobody has signed for", func(c *client.Contracts, o *bind.TransactOpts, ids [][32]byte) (*types.Transaction, error) {
		return c.SupplyChain.EndHandoff(o, ids)
	})

	var orderFile string
	var dispenseDoses uint32
	dispense := &cobra.Command{
		Use: "dispense UNIT", Short: "Dispense against a signed order (pharmacy worker)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseHash(args[0])
			if err != nil {
				return err
			}
			var so client.SignedOrder
			if err := client.ReadJSON(orderFile, &so); err != nil {
				return err
			}
			if err := so.CheckOffChain(); err != nil {
				return err
			}
			n := dispenseDoses
			if n == 0 {
				n = so.Order.Doses
			}
			_, _, err = s.send(cmd, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.SupplyChain.Dispense(o, id, n, so.Order.Binding(), so.Signature)
			})
			return err
		},
	}
	dispense.Flags().StringVar(&orderFile, "order", "", "signed order file from the prescriber")
	dispense.Flags().Uint32Var(&dispenseDoses, "doses", 0, "doses to dispense (default: the whole order)")
	_ = dispense.MarkFlagRequired("order")

	sealed := func(use, short string, f func(c *client.Contracts, o *bind.TransactOpts, id, hash common.Hash) (*types.Transaction, error)) *cobra.Command {
		var evidence string
		cmd := s.txCmd(use+" UNIT", short, 1, func(args []string) (sendFunc, error) {
			id, err := parseHash(args[0])
			if err != nil {
				return nil, err
			}
			file, err := client.SealFile(evidence)
			return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return f(c, o, id, file.Commitment)
			}, err
		})
		cmd.Flags().StringVar(&evidence, "evidence", "", "private file explaining why; only a salted hash goes on the chain")
		_ = cmd.MarkFlagRequired("evidence")
		return cmd
	}
	requestRetire := sealed("request-retirement", "Ask an inspector to retire an expired, recalled or destroyed unit", func(c *client.Contracts, o *bind.TransactOpts, id, h common.Hash) (*types.Transaction, error) {
		return c.SupplyChain.RequestRetirement(o, id, h)
	})
	confirmRetire := sealed("confirm-retirement", "Confirm a unit is out of use (lab worker)", func(c *client.Contracts, o *bind.TransactOpts, id, h common.Hash) (*types.Transaction, error) {
		return c.SupplyChain.ConfirmRetirement(o, id, h)
	})
	cancelRetire := s.txCmd("cancel-retirement UNIT", "Withdraw a retirement request", 1, func(args []string) (sendFunc, error) {
		id, err := parseHash(args[0])
		return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			return c.SupplyChain.CancelRetirement(o, id)
		}, err
	})

	show := &cobra.Command{
		Use: "show UNIT", Short: "Show a unit, who handled it and what they have locked", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseHash(args[0])
			if err != nil {
				return err
			}
			c, err := s.contracts(cmd.Context())
			if err != nil {
				return err
			}
			call := &bind.CallOpts{Context: cmd.Context()}
			u, err1 := c.SupplyChain.GetUnit(call, id)
			hs, err2 := c.SupplyChain.HandlersOf(call, id)
			if err := errors.Join(err1, err2); err != nil {
				return err
			}
			if u.Status == 0 {
				return errors.New("no such unit")
			}
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "unit: %s\nstatus: %s\nfrozen by a claim: %t\nlast signed for by: %d\n", id, unitStates.of(u.Status), u.Disputed, u.Custodian)
			if u.Recipient != 0 {
				fmt.Fprintf(w, "on its way to: %d\n", u.Recipient)
			}
			fmt.Fprintf(w, "doses: %d (%d dispensed)\nproduct: %s\n", u.Doses, u.Dispensed, common.Hash(u.ProductId))
			for _, h := range hs {
				fmt.Fprintf(w, "handler %d locked: %s\n", h.OrgId, client.FormatAmount(h.Locked, c.TokenDecimals))
			}
			return nil
		},
	}
	history := &cobra.Command{
		Use: "history UNIT", Short: "Show every signature on a unit, oldest first", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseHash(args[0])
			if err != nil {
				return err
			}
			return s.printHistory(cmd, id)
		},
	}
	return group("unit", "Units and signed handoffs", commission, ship, receive, end, dispense, requestRetire, cancelRetire, confirmRetire, show, history)
}

func (s *session) printHistory(cmd *cobra.Command, unit common.Hash) error {
	ctx := cmd.Context()
	c, err := s.contracts(ctx)
	if err != nil {
		return err
	}
	parsed, err := b.SupplyChainMetaData.GetAbi()
	if err != nil {
		return err
	}
	head, err := s.eth.BlockNumber(ctx)
	if err != nil {
		return err
	}
	const span = 5_000 // nodes cap the range of one query
	found := false
	for from := c.Block; from <= head; from += span {
		logs, err := s.logs(ctx, c.Deployment.SupplyChain, unit, from, min(from+span-1, head))
		if err != nil {
			return err
		}
		for _, l := range logs {
			ev, err := parsed.EventByID(l.Topics[0])
			if err != nil {
				return err
			}
			fields := map[string]any{}
			if err := c.SupplyChainEvent(fields, ev.Name, l); err != nil {
				return err
			}
			delete(fields, "unitId")
			var parts []string
			for k, v := range fields {
				if h, ok := v.([32]byte); ok {
					v = common.Hash(h)
				}
				parts = append(parts, fmt.Sprintf("%s=%v", k, v))
			}
			sort.Strings(parts)
			fmt.Fprintf(cmd.OutOrStdout(), "block %d %s %s\n", l.BlockNumber, ev.Name, strings.Join(parts, " "))
			found = true
		}
	}
	if !found {
		return errors.New("no such unit")
	}
	return nil
}

func (s *session) logs(ctx context.Context, addr common.Address, unit common.Hash, from, to uint64) ([]types.Log, error) {
	return s.eth.FilterLogs(ctx, ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(from), ToBlock: new(big.Int).SetUint64(to),
		Addresses: []common.Address{addr}, Topics: [][]common.Hash{nil, {unit}},
	})
}

func rxCmd(s *session) *cobra.Command {
	var pharmacy, doses uint32
	var ndc, patient, out string
	var days int
	var hospital bool
	issue := &cobra.Command{
		Use: "issue", Short: "Sign an order for a pharmacy (prescriber; nothing is sent to the chain)", Args: cobra.NoArgs,
		Long: `Signs a prescription or hospital medication order. The output file contains
patient details, so send it to the pharmacy over a private channel only.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if doses == 0 || pharmacy == 0 || days < 1 || days > 180 {
				return errors.New("need --pharmacy, --doses and --days between 1 and 180")
			}
			c, err := s.contracts(cmd.Context())
			if err != nil {
				return err
			}
			key, err := s.privateKey()
			if err != nil {
				return err
			}
			raw, err := os.ReadFile(patient)
			if err != nil {
				return err
			}
			record, err := client.Seal(raw)
			if err != nil {
				return err
			}
			// Start at the chain's own time, which may trail this computer's clock.
			head, err := s.eth.HeaderByNumber(cmd.Context(), nil)
			if err != nil {
				return err
			}
			o := client.Order{
				Prescriber: crypto.PubkeyToAddress(key.PublicKey), PharmacyID: pharmacy, ProductID: client.ProductID(ndc),
				Doses: doses, ValidFrom: head.Time, ExpiresAt: head.Time + uint64(days)*86400, PatientCommitment: record.Commitment,
			}
			if hospital {
				o.Kind = client.KindHospitalOrder
			}
			sig, err := client.SignOrder(o, key, c.ChainID, c.Deployment.Prescriptions)
			if err != nil {
				return err
			}
			if err := client.WritePrivate(out, client.SignedOrder{Order: o, Signature: sig, Patient: record}); err != nil {
				return err
			}
			id, err := o.Digest(c.ChainID, c.Deployment.Prescriptions)
			fmt.Fprintf(cmd.OutOrStdout(), "order: %s\nfile: %s (private: contains patient details)\n", id, out)
			return err
		},
	}
	f := issue.Flags()
	f.Uint32Var(&pharmacy, "pharmacy", 0, "pharmacy company ID")
	f.StringVar(&ndc, "ndc", "", "National Drug Code of the product")
	f.Uint32Var(&doses, "doses", 0, "doses ordered")
	f.IntVar(&days, "days", 30, "days the order stays valid")
	f.StringVar(&patient, "patient", "", "private JSON file with patient details")
	f.BoolVar(&hospital, "hospital", false, "hospital medication order instead of a prescription")
	f.StringVar(&out, "out", "", "file to write")
	for _, name := range []string{"pharmacy", "ndc", "doses", "patient", "out"} {
		_ = issue.MarkFlagRequired(name)
	}
	load := func(path string) (client.SignedOrder, error) {
		var so client.SignedOrder
		if err := client.ReadJSON(path, &so); err != nil {
			return so, err
		}
		return so, so.CheckOffChain()
	}
	verify := &cobra.Command{
		Use: "verify FILE", Short: "Check an order's signature, prescriber, dates and remaining doses", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			so, err := load(args[0])
			if err != nil {
				return err
			}
			c, err := s.contracts(cmd.Context())
			if err != nil {
				return err
			}
			v, err := c.Prescriptions.Verify(&bind.CallOpts{Context: cmd.Context()}, so.Order.Binding(), so.Signature)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "valid order: %s\npharmacy: %d\nremaining doses: %d\nexpires: %s\n", common.Hash(v.Id),
				so.Order.PharmacyID, v.Remaining, time.Unix(int64(so.Order.ExpiresAt), 0).UTC().Format(time.RFC3339))
			return nil
		},
	}
	revoke := s.txCmd("revoke FILE", "Cancel an order (the prescriber who signed it)", 1, func(args []string) (sendFunc, error) {
		so, err := load(args[0])
		return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			return c.Prescriptions.Revoke(o, so.Order.Binding())
		}, err
	})
	return group("rx", "Prescriptions and hospital orders", issue, verify, revoke)
}
