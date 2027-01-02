package main

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"blockpharma/client"
)

// session holds connection flags and opens connections when a command needs them.
type session struct {
	rpcURL, deployment, keyFile, passwordFile string

	eth     *ethclient.Client
	chainID *big.Int
	key     *ecdsa.PrivateKey
}

func (s *session) connect(ctx context.Context) (client.Backend, error) {
	if s.eth == nil {
		eth, err := ethclient.DialContext(ctx, s.rpcURL)
		if err != nil {
			return nil, err
		}
		id, err := eth.ChainID(ctx)
		if err != nil {
			return nil, fmt.Errorf("cannot reach the node at %s: %w", s.rpcURL, err)
		}
		s.eth, s.chainID = eth, id
	}
	return client.PaddedGas{Backend: s.eth}, nil
}

func (s *session) contracts(ctx context.Context) (*client.Contracts, error) {
	d, err := client.LoadDeployment(s.deployment)
	if err != nil {
		return nil, err
	}
	backend, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	if s.chainID.Cmp(new(big.Int).SetUint64(d.ChainID)) != 0 {
		return nil, fmt.Errorf("%s is for chain %d but the node is on chain %s", s.deployment, d.ChainID, s.chainID)
	}
	return client.Bind(d, backend)
}

func (s *session) privateKey() (*ecdsa.PrivateKey, error) {
	if s.key != nil {
		return s.key, nil
	}
	if s.keyFile == "" {
		return nil, errors.New("this command signs: pass --key or set BPHARM_KEY")
	}
	raw, err := os.ReadFile(s.keyFile)
	if err != nil {
		return nil, err
	}
	password, err := s.password("Key password: ")
	if err != nil {
		return nil, err
	}
	k, err := keystore.DecryptKey(raw, password)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", s.keyFile, err)
	}
	s.key = k.PrivateKey
	return s.key, nil
}

func (s *session) password(prompt string) (string, error) {
	if s.passwordFile != "" {
		raw, err := os.ReadFile(s.passwordFile)
		return strings.TrimRight(string(raw), "\r\n"), err
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", errors.New("no terminal to ask for the password: pass --password-file")
	}
	fmt.Fprint(os.Stderr, prompt)
	raw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	return string(raw), err
}

func (s *session) signer(ctx context.Context) (*bind.TransactOpts, error) {
	key, err := s.privateKey()
	if err != nil {
		return nil, err
	}
	if _, err := s.connect(ctx); err != nil {
		return nil, err
	}
	auth, err := bind.NewKeyedTransactorWithChainID(key, s.chainID)
	if err != nil {
		return nil, err
	}
	auth.Context = ctx
	return auth, nil
}

type sendFunc func(*client.Contracts, *bind.TransactOpts) (*types.Transaction, error)

// send signs one contract transaction, waits for it and prints its hash.
func (s *session) send(cmd *cobra.Command, f sendFunc) (*client.Contracts, *types.Receipt, error) {
	ctx := cmd.Context()
	c, err := s.contracts(ctx)
	if err != nil {
		return nil, nil, err
	}
	auth, err := s.signer(ctx)
	if err != nil {
		return nil, nil, err
	}
	tx, err := f(c, auth)
	if err != nil {
		return nil, nil, err
	}
	r, err := client.Wait(ctx, s.eth, tx)
	if err != nil {
		return nil, nil, err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "tx: %s (block %s)\n", tx.Hash(), r.BlockNumber)
	return c, r, nil
}

// txCmd builds a command that sends exactly one transaction.
func (s *session) txCmd(use, short string, nArgs int, build func(args []string) (sendFunc, error)) *cobra.Command {
	return &cobra.Command{
		Use: use, Short: short, Args: cobra.ExactArgs(nArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			f, err := build(args)
			if err != nil {
				return err
			}
			_, _, err = s.send(cmd, f)
			return err
		},
	}
}

func group(use, short string, cmds ...*cobra.Command) *cobra.Command {
	g := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() }}
	g.AddCommand(cmds...)
	return g
}

func parseAddress(s string) (common.Address, error) {
	if !common.IsHexAddress(s) || common.HexToAddress(s) == (common.Address{}) {
		return common.Address{}, fmt.Errorf("%q is not an address", s)
	}
	return common.HexToAddress(s), nil
}

func parseOrg(s string) (uint32, error) {
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("%q is not a company ID", s)
	}
	return uint32(n), nil
}

func parseHash(s string) (common.Hash, error) {
	raw, err := hexutil.Decode(s)
	if err != nil || len(raw) != 32 {
		return common.Hash{}, fmt.Errorf("%q is not a 32-byte hex ID", s)
	}
	return common.BytesToHash(raw), nil
}

func parseHashes(args []string) ([][32]byte, error) {
	out := make([][32]byte, len(args))
	for i, a := range args {
		h, err := parseHash(a)
		if err != nil {
			return nil, err
		}
		out[i] = h
	}
	return out, nil
}

func parseCase(s string) (*big.Int, error) {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok || n.Sign() <= 0 {
		return nil, fmt.Errorf("%q is not a case number", s)
	}
	return n, nil
}

func parseRetirement(s string) (uint32, error) {
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("%q is not a retirement number", s)
	}
	return uint32(n), nil
}

// names maps a contract enum to words.
type names []string

func (n names) of(i uint8) string {
	if int(i) < len(n) {
		return n[i]
	}
	return fmt.Sprintf("unknown(%d)", i)
}

func (n names) parse(s string) (uint8, error) {
	for i, name := range n {
		if i > 0 && name == s {
			return uint8(i), nil
		}
	}
	return 0, fmt.Errorf("%q is not one of: %s", s, strings.Join(n[1:], ", "))
}

var (
	roles            = names{"none", "manufacturer", "distributor", "pharmacy", "prescriber", "lab"}
	facilities       = names{"none", "retail", "hospital", "hospice", "cancer-center"}
	unitStates       = names{"unknown", "in stock", "in transit", "retirement requested", "dispensed", "retired", "condemned", "retirement confirmed"}
	retirementStates = names{"unknown", "waiting for a lab draw", "with a lab", "confirmed", "rejected"}
	caseKinds        = names{"tampering", "missing", "abnormal volume"}
	caseStates       = names{"unknown", "open", "contested", "upheld", "rejected", "voided"}
)
