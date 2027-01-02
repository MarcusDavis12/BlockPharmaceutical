package main

import (
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/spf13/cobra"

	"blockpharma/client"
)

func orgCmd(s *session) *cobra.Command {
	var role, facility, admin, record string
	var doses uint64
	admit := &cobra.Command{
		Use: "admit", Short: "Admit a company after checking its licence (governance)", Args: cobra.NoArgs,
		Long: `Admits a company. --record is a private JSON file with its name and licences.
Only a salted hash of it goes on the chain; the salt is saved next to the file
as RECORD.sealed.json. Keep both: they prove later what was checked.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			r, err := roles.parse(role)
			if err != nil {
				return err
			}
			var f uint8
			if facility != "" {
				if f, err = facilities.parse(facility); err != nil {
					return err
				}
			}
			addr, err := parseAddress(admin)
			if err != nil {
				return err
			}
			commitment, err := sealJSONFile(record)
			if err != nil {
				return err
			}
			c, receipt, err := s.send(cmd, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.Registry.AdmitOrg(o, r, f, addr, doses, commitment)
			})
			if err != nil {
				return err
			}
			for _, l := range receipt.Logs {
				if ev, err := c.Registry.ParseOrgAdmitted(*l); err == nil {
					fmt.Fprintf(cmd.OutOrStdout(), "org: %d\n", ev.OrgId)
					return nil
				}
			}
			return errors.New("admission event missing from the receipt")
		},
	}
	f := admit.Flags()
	f.StringVar(&role, "role", "", "manufacturer, distributor, pharmacy, prescriber or lab")
	f.StringVar(&facility, "facility", "", "pharmacies only: retail, hospital, hospice or cancer-center")
	f.StringVar(&admin, "admin", "", "address that manages the company")
	f.Uint64Var(&doses, "monthly-doses", 0, "approved volume (every role except lab)")
	f.StringVar(&record, "record", "", "private JSON file with the company's name and licences")
	for _, name := range []string{"role", "admin", "record"} {
		_ = admit.MarkFlagRequired(name)
	}

	simple := func(use, short string, f func(c *client.Contracts, o *bind.TransactOpts, id uint32) (*types.Transaction, error)) *cobra.Command {
		return s.txCmd(use+" ORG", short, 1, func(args []string) (sendFunc, error) {
			id, err := parseOrg(args[0])
			return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) { return f(c, o, id) }, err
		})
	}
	join := simple("join", "Accept the current member terms (company admin)", func(c *client.Contracts, o *bind.TransactOpts, id uint32) (*types.Transaction, error) {
		terms, err := c.Registry.TermsHash(nil)
		if err != nil {
			return nil, err
		}
		return c.Registry.JoinNetwork(o, id, terms)
	})
	suspend := simple("suspend", "Suspend a company (governance)", func(c *client.Contracts, o *bind.TransactOpts, id uint32) (*types.Transaction, error) {
		return c.Registry.SetSuspended(o, id, true)
	})
	resume := simple("resume", "Lift a suspension (governance)", func(c *client.Contracts, o *bind.TransactOpts, id uint32) (*types.Transaction, error) {
		return c.Registry.SetSuspended(o, id, false)
	})
	acceptAdmin := simple("accept-admin", "Take over as company admin", func(c *client.Contracts, o *bind.TransactOpts, id uint32) (*types.Transaction, error) {
		return c.Registry.AcceptAdmin(o, id)
	})
	withAddress := func(use, short string, f func(c *client.Contracts, o *bind.TransactOpts, id uint32, a common.Address) (*types.Transaction, error)) *cobra.Command {
		return s.txCmd(use+" ORG ADDRESS", short, 2, func(args []string) (sendFunc, error) {
			id, err1 := parseOrg(args[0])
			addr, err2 := parseAddress(args[1])
			return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) { return f(c, o, id, addr) }, errors.Join(err1, err2)
		})
	}
	proposeAdmin := withAddress("propose-admin", "Offer the admin role to another address (company admin)", func(c *client.Contracts, o *bind.TransactOpts, id uint32, a common.Address) (*types.Transaction, error) {
		return c.Registry.ProposeAdmin(o, id, a)
	})
	resetAdmin := withAddress("reset-admin", "Replace a lost admin key (governance)", func(c *client.Contracts, o *bind.TransactOpts, id uint32, a common.Address) (*types.Transaction, error) {
		return c.Registry.ResetAdmin(o, id, a)
	})
	volume := s.txCmd("set-volume ORG DOSES", "Change a company's approved monthly doses (governance)", 2, func(args []string) (sendFunc, error) {
		id, err := parseOrg(args[0])
		n, ok := new(big.Int).SetString(args[1], 10)
		if !ok || !n.IsUint64() {
			err = errors.Join(err, fmt.Errorf("%q is not a dose count", args[1]))
			n = new(big.Int)
		}
		return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			return c.Registry.SetMonthlyDoses(o, id, n.Uint64())
		}, err
	})

	show := &cobra.Command{
		Use: "show ORG", Short: "Show a company's public record, bond and volume", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseOrg(args[0])
			if err != nil {
				return err
			}
			c, err := s.contracts(cmd.Context())
			if err != nil {
				return err
			}
			call := &bind.CallOpts{Context: cmd.Context()}
			o, err := c.Registry.GetOrg(call, id)
			if err != nil {
				return err
			}
			if o.Role == 0 {
				return fmt.Errorf("there is no company %d", id)
			}
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "org: %d\nrole: %s\nadmin: %s\njoined: %t\nsuspended: %t\n", id, roles.of(o.Role), o.Admin, o.AcceptedTerms != [32]byte{}, o.Suspended)
			if o.MonthlyDoses > 0 {
				fmt.Fprintf(w, "approved monthly doses: %d\n", o.MonthlyDoses)
			}
			if err := printBond(cmd, c, id); err != nil {
				return err
			}
			if roles.of(o.Role) == "prescriber" {
				p, err := c.Policy.PrescriberStatus(call, id)
				if err != nil {
					return err
				}
				fmt.Fprintf(w, "dispensed on its orders this period: %d\n", p.Prescribed)
			}
			if o.Facility == 0 {
				return nil
			}
			v, err := c.Policy.Status(call, id)
			if err != nil {
				return err
			}
			fmt.Fprintf(w, "facility: %s\nexpected level: %s\nreceived in the current window: %s\ndispensed this period, within prescribers' approved volumes: %d\n",
				facilities.of(o.Facility), v.Expected, v.Usage, v.Dispensed)
			return nil
		},
	}
	return group("org", "Companies", admit, join, show, suspend, resume, volume, proposeAdmin, acceptAdmin, resetAdmin)
}

// sealJSONFile commits to a private JSON record, saving the salt beside it.
func sealJSONFile(path string) (common.Hash, error) {
	sealed, err := loadOrSeal(path)
	return sealed.Commitment, err
}

func workerCmd(s *session) *cobra.Command {
	pair := func(use, short string, f func(c *client.Contracts, o *bind.TransactOpts, id uint32, a common.Address) (*types.Transaction, error)) *cobra.Command {
		return s.txCmd(use+" ORG ADDRESS", short, 2, func(args []string) (sendFunc, error) {
			id, err1 := parseOrg(args[0])
			addr, err2 := parseAddress(args[1])
			return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) { return f(c, o, id, addr) }, errors.Join(err1, err2)
		})
	}
	return group("worker", "Workers who sign for a company",
		pair("invite", "Invite a worker's address (company admin)", func(c *client.Contracts, o *bind.TransactOpts, id uint32, a common.Address) (*types.Transaction, error) {
			return c.Registry.InviteWorker(o, id, a)
		}),
		pair("cancel-invite", "Withdraw an invitation (company admin)", func(c *client.Contracts, o *bind.TransactOpts, id uint32, a common.Address) (*types.Transaction, error) {
			return c.Registry.CancelInvite(o, id, a)
		}),
		s.txCmd("accept ORG", "Accept an invitation with the worker's own key", 1, func(args []string) (sendFunc, error) {
			id, err := parseOrg(args[0])
			return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.Registry.AcceptInvite(o, id)
			}, err
		}),
		s.txCmd("remove ADDRESS", "Remove a worker (company admin)", 1, func(args []string) (sendFunc, error) {
			addr, err := parseAddress(args[0])
			return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.Registry.RemoveWorker(o, addr)
			}, err
		}),
	)
}

func printBond(cmd *cobra.Command, c *client.Contracts, id uint32) error {
	call := &bind.CallOpts{Context: cmd.Context()}
	a, err1 := c.Vault.Account(call, id)
	min, err2 := c.Vault.MinimumBond(call, id)
	free, err3 := c.Vault.FreeBond(call, id)
	if err := errors.Join(err1, err2, err3); err != nil {
		return err
	}
	usd := func(n *big.Int) string { return client.FormatAmount(n, c.TokenDecimals) }
	w := cmd.OutOrStdout()
	fmt.Fprintf(w, "bond: %s\nbond required: %s\nlocked: %s\nfree: %s\n", usd(a.Total), usd(min), usd(a.Locked), usd(free))
	if a.Withdrawing.Sign() > 0 {
		fmt.Fprintf(w, "withdrawing: %s (from %s)\n", usd(a.Withdrawing), time.Unix(int64(a.WithdrawableAt), 0).UTC().Format(time.RFC3339))
	}
	if a.Holds > 0 {
		fmt.Fprintf(w, "open claims or assigned cases: %d\n", a.Holds)
	}
	return nil
}

func bondCmd(s *session) *cobra.Command {
	deposit := &cobra.Command{
		Use: "deposit ORG AMOUNT", Short: "Post bond for a company from the signer's tokens", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseOrg(args[0])
			if err != nil {
				return err
			}
			c, err := s.contracts(cmd.Context())
			if err != nil {
				return err
			}
			amount, err := client.ParseAmount(args[1], c.TokenDecimals)
			if err != nil {
				return err
			}
			if _, _, err := s.send(cmd, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.Token.Approve(o, c.Deployment.Vault, amount)
			}); err != nil {
				return err
			}
			_, _, err = s.send(cmd, func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.Vault.Deposit(o, id, amount)
			})
			return err
		},
	}
	request := s.txCmd("request-withdrawal ORG AMOUNT", "Start the withdrawal delay (company admin)", 2, func(args []string) (sendFunc, error) {
		id, err := parseOrg(args[0])
		return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			amount, err := client.ParseAmount(args[1], c.TokenDecimals)
			if err != nil {
				return nil, err
			}
			return c.Vault.RequestWithdrawal(o, id, amount)
		}, err
	})
	cancel := s.txCmd("cancel-withdrawal ORG", "Keep the bond posted (company admin)", 1, func(args []string) (sendFunc, error) {
		id, err := parseOrg(args[0])
		return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			return c.Vault.CancelWithdrawal(o, id)
		}, err
	})
	withdraw := s.txCmd("withdraw ORG ADDRESS", "Pay out a requested withdrawal (company admin)", 2, func(args []string) (sendFunc, error) {
		id, err1 := parseOrg(args[0])
		to, err2 := parseAddress(args[1])
		return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			return c.Vault.Withdraw(o, id, to)
		}, errors.Join(err1, err2)
	})
	pay := s.txCmd("pay-treatment-fund", "Send collected penalties to the treatment fund (anyone)", 0, func([]string) (sendFunc, error) {
		return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			return c.Vault.PayTreatmentFund(o)
		}, nil
	})
	return group("bond", "Company bonds", deposit, request, cancel, withdraw, pay)
}
