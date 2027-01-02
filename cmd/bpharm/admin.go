package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/google/uuid"
	"github.com/spf13/cobra"

	"blockpharma/client"
	b "blockpharma/contracts/bindings"
)

func keyCmd(s *session) *cobra.Command {
	var light bool
	create := &cobra.Command{
		Use: "new FILE", Short: "Create an encrypted signing key", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			password, err := s.password("New key password: ")
			if err != nil {
				return err
			}
			if s.passwordFile == "" {
				again, err := s.password("Repeat password: ")
				if err != nil {
					return err
				}
				if again != password {
					return errors.New("passwords do not match")
				}
			}
			if password == "" {
				return errors.New("password is empty")
			}
			key, err := crypto.GenerateKey()
			if err != nil {
				return err
			}
			id, err := uuid.NewRandom()
			if err != nil {
				return err
			}
			n, p := keystore.StandardScryptN, keystore.StandardScryptP
			if light {
				n, p = keystore.LightScryptN, keystore.LightScryptP
			}
			addr := crypto.PubkeyToAddress(key.PublicKey)
			raw, err := keystore.EncryptKey(&keystore.Key{Id: id, Address: addr, PrivateKey: key}, password, n, p)
			if err != nil {
				return err
			}
			if err := client.WritePrivate(args[0], json.RawMessage(raw)); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "address: %s\n", addr)
			return nil
		},
	}
	create.Flags().BoolVar(&light, "light", false, "faster but weaker encryption, for development")
	show := &cobra.Command{
		Use: "address FILE", Short: "Show the address of a key file", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var k struct {
				Address string `json:"address"`
			}
			if err := client.ReadJSON(args[0], &k); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "address: %s\n", common.HexToAddress(k.Address))
			return nil
		},
	}
	return group("key", "Create and inspect signing keys", create, show)
}

func configCmd() *cobra.Command {
	return &cobra.Command{
		Use: "config", Short: "Print the default rules as JSON, to edit and pass to deploy", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(client.DefaultConfig())
		},
	}
}

func deployCmd(s *session) *cobra.Command {
	var configFile, terms string
	var devToken bool
	cmd := &cobra.Command{
		Use: "deploy", Short: "Deploy the contracts and write the deployment file", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cfg := cmd.Context(), client.DefaultConfig()
			if configFile != "" {
				if err := client.ReadJSON(configFile, &cfg); err != nil {
					return err
				}
			}
			if _, err := os.Stat(s.deployment); err == nil {
				return fmt.Errorf("%s already exists", s.deployment)
			}
			if terms != "" {
				text, err := os.ReadFile(terms)
				if err != nil {
					return err
				}
				cfg.TermsHash = crypto.Keccak256Hash(text)
			}
			auth, err := s.signer(ctx)
			if err != nil {
				return err
			}
			backend, err := s.connect(ctx)
			if err != nil {
				return err
			}
			if devToken {
				if cfg.Token != (common.Address{}) {
					return errors.New("the config names a token: drop --dev-token")
				}
				addr, tx, _, err := b.DeployDevUSD(auth, backend, auth.From)
				if err != nil {
					return err
				}
				if _, err := client.Wait(ctx, backend, tx); err != nil {
					return err
				}
				cfg.Token = addr
				fmt.Fprintln(cmd.ErrOrStderr(), "Using a development token with no value.")
			}
			d, err := client.Deploy(ctx, auth, backend, s.chainID.Uint64(), cfg)
			if err != nil {
				return err
			}
			if err := d.Save(s.deployment); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "deployment: %s\ntoken: %s\nregistry: %s\n", filepath.Clean(s.deployment), d.Token, d.Registry)
			return nil
		},
	}
	cmd.Flags().StringVar(&configFile, "config", "", "rules file (see the config command)")
	cmd.Flags().StringVar(&terms, "terms", "", "member terms document; its hash goes on the chain")
	cmd.Flags().BoolVar(&devToken, "dev-token", false, "deploy a worthless stand-in dollar token (local networks only)")
	return cmd
}

func govCmd(s *session) *cobra.Command {
	many := func(use, short string, nArgs int, steps func(cmd *cobra.Command, args []string) (map[string]sendFunc, []string, error)) *cobra.Command {
		return &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(nArgs), RunE: func(cmd *cobra.Command, args []string) error {
			todo, order, err := steps(cmd, args)
			if err != nil {
				return err
			}
			for _, name := range order {
				if _, _, err := s.send(cmd, todo[name]); err != nil {
					return fmt.Errorf("%s: %w", name, client.Explain(err))
				}
			}
			return nil
		}}
	}
	accept := many("accept", "Accept ownership of all contracts after deployment", 0,
		func(*cobra.Command, []string) (map[string]sendFunc, []string, error) {
			return map[string]sendFunc{
				"registry": func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
					return c.Registry.AcceptOwnership(o)
				},
				"vault": func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
					return c.Vault.AcceptOwnership(o)
				},
				"policy": func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
					return c.Policy.AcceptOwnership(o)
				},
				"supply chain": func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
					return c.SupplyChain.AcceptOwnership(o)
				},
				"reports": func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
					return c.Reports.AcceptOwnership(o)
				},
			}, []string{"registry", "vault", "policy", "supply chain", "reports"}, nil
		})
	apply := many("apply-rates CONFIG", "Apply the bond, lock, penalty and claim-window values of a rules file", 1,
		func(cmd *cobra.Command, args []string) (map[string]sendFunc, []string, error) {
			cfg := client.DefaultConfig()
			if err := client.ReadJSON(args[0], &cfg); err != nil {
				return nil, nil, err
			}
			c, err := s.contracts(cmd.Context())
			if err != nil {
				return nil, nil, err
			}
			r, err := cfg.Rates(c.TokenDecimals)
			if err != nil {
				return nil, nil, err
			}
			return map[string]sendFunc{
				"bond rates": func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
					return c.Vault.SetBondRates(o, r.ManufacturerFloor, r.DistributorFloor, r.PharmacyFloor, r.PrescriberFloor, r.LabFloor, r.BondPerMonthlyDose)
				},
				"lock rates": func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
					return c.SupplyChain.SetLockRates(o, r.LockPerDose, r.ExcessMultiplier)
				},
				"retirement rules": func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
					return c.SupplyChain.SetRetirementRules(o, r.Retirement)
				},
				"report rules": func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
					return c.Reports.SetParams(o, r.Reports)
				},
			}, []string{"bond rates", "lock rates", "retirement rules", "report rules"}, nil
		})
	terms := s.txCmd("set-terms FILE", "Set the terms that new members accept", 1, func(args []string) (sendFunc, error) {
		text, err := os.ReadFile(args[0])
		return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			return c.Registry.SetTerms(o, crypto.Keccak256Hash(text))
		}, err
	})
	fund := s.txCmd("set-treatment-fund ADDRESS", "Set who receives penalties", 1, func(args []string) (sendFunc, error) {
		addr, err := parseAddress(args[0])
		return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			return c.Vault.SetTreatmentFund(o, addr)
		}, err
	})
	facility := s.txCmd("set-facility-multiplier FACILITY BPS", "Set a facility type's exception (10000 = none, 30000 = three times)", 2,
		func(args []string) (sendFunc, error) {
			f, err := facilities.parse(args[0])
			bps, ok := new(big.Int).SetString(args[1], 10)
			if !ok {
				err = errors.Join(err, fmt.Errorf("%q is not a number", args[1]))
			}
			return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.Policy.SetFacilityMultiplier(o, f, bps)
			}, err
		})
	assign := s.txCmd("assign-retirement-lab RETIREMENT LAB", "Choose the lab for a retirement request whose draw lapsed", 2,
		func(args []string) (sendFunc, error) {
			id, err1 := parseRetirement(args[0])
			lab, err2 := parseOrg(args[1])
			return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
				return c.SupplyChain.AssignLapsedRetirement(o, id, lab)
			}, errors.Join(err1, err2)
		})
	return group("gov", "Governance actions", accept, apply, terms, fund, facility, assign)
}

func fundCmd(s *session) *cobra.Command {
	var amount string
	gas := &cobra.Command{
		Use: "gas ADDRESS", Short: "Send native tokens so an address can pay fees", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			to, err := parseAddress(args[0])
			if err != nil {
				return err
			}
			value, err := client.ParseAmount(amount, 18)
			if err != nil {
				return err
			}
			return s.transfer(cmd, to, value)
		},
	}
	gas.Flags().StringVar(&amount, "amount", "1", "amount in PHARM")
	mint := s.txCmd("mint-dev-usd ADDRESS AMOUNT", "Mint the development token (its deployer only)", 2, func(args []string) (sendFunc, error) {
		to, err := parseAddress(args[0])
		return func(c *client.Contracts, o *bind.TransactOpts) (*types.Transaction, error) {
			n, err := client.ParseAmount(args[1], c.TokenDecimals)
			if err != nil {
				return nil, err
			}
			token, err := b.NewDevUSD(c.Deployment.Token, s.eth)
			if err != nil {
				return nil, err
			}
			return token.Mint(o, to, n)
		}, err
	})
	return group("fund", "Fund addresses", gas, mint)
}

func (s *session) transfer(cmd *cobra.Command, to common.Address, value *big.Int) error {
	ctx := cmd.Context()
	auth, err := s.signer(ctx)
	if err != nil {
		return err
	}
	backend, err := s.connect(ctx)
	if err != nil {
		return err
	}
	auth.Value = value
	auth.GasLimit = 21_000 // a plain transfer; contracts are not meant to be funded here
	tx, err := bind.NewBoundContract(to, abi.ABI{}, backend, backend, backend).RawTransact(auth, nil)
	if err != nil {
		return err
	}
	if _, err := client.Wait(ctx, backend, tx); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "tx: %s\n", tx.Hash())
	return nil
}
