// Package e2e runs the real binaries: a multi-validator network and the member
// CLI. Nothing here calls the contracts directly.
package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"blockpharma/client"
)

const validators = 4

type network struct {
	t         *testing.T
	dir       string
	node, cli string
	base      int
	mu        sync.Mutex
	procs     map[int]*exec.Cmd
}

func (n *network) path(parts ...string) string {
	return filepath.Join(append([]string{n.dir}, parts...)...)
}
func (n *network) rpc(i int) string { return fmt.Sprintf("http://127.0.0.1:%d", n.base+10*i+2) }

func (n *network) write(name, content string) string {
	n.t.Helper()
	if err := os.WriteFile(n.path(name), []byte(content), 0o600); err != nil {
		n.t.Fatal(err)
	}
	return n.path(name)
}

// try runs the CLI as the named key and returns its output.
func (n *network) try(key string, args ...string) (string, error) {
	cmd := exec.Command(n.cli, args...)
	cmd.Dir = n.dir
	cmd.Env = append(os.Environ(), "BPHARM_RPC="+n.rpc(0), "BPHARM_DEPLOYMENT="+n.path("deployment.json"),
		"BPHARM_PASSWORD_FILE="+n.path("password"), "BPHARM_KEY="+n.path(key+".key"))
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (n *network) run(key string, args ...string) string {
	out, err := n.try(key, args...)
	if err != nil {
		n.t.Errorf("%s: bpharm %s\n%s", key, strings.Join(args, " "), out)
		panic(errStop)
	}
	return out
}

func (n *network) refused(want, key string, args ...string) {
	n.t.Helper()
	out, err := n.try(key, args...)
	if err == nil || !strings.Contains(out, want) {
		n.t.Fatalf("%s: bpharm %s: want refusal %q, got %v\n%s", key, strings.Join(args, " "), want, err, out)
	}
}

var errStop = fmt.Errorf("stop")

// parallel runs independent setups at once; each uses its own keys.
func (n *network) parallel(fs ...func()) {
	n.t.Helper()
	var wg sync.WaitGroup
	for _, f := range fs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil && r != errStop {
					n.t.Errorf("%v", r)
				}
			}()
			f()
		}()
	}
	wg.Wait()
	if n.t.Failed() {
		n.t.FailNow()
	}
}

func field(t *testing.T, out, name string) string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(name) + `: (\S+)`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no %q in:\n%s", name, out)
	}
	return m[1]
}

func (n *network) expect(out string, lines ...string) {
	n.t.Helper()
	for _, l := range lines {
		if !strings.Contains(out, l) {
			n.t.Fatalf("missing %q in:\n%s", l, out)
		}
	}
}

func (n *network) start(i int) {
	n.t.Helper()
	log, err := os.OpenFile(n.path(fmt.Sprintf("node%d.log", i)), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		n.t.Fatal(err)
	}
	defer log.Close()
	cmd := exec.Command(n.node, "start", "--home", n.path("net", "node"+strconv.Itoa(i)), "--log_no_color")
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		n.t.Fatal(err)
	}
	n.procs[i] = cmd
}

func (n *network) stop(i int) {
	if cmd := n.procs[i]; cmd != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan struct{})
		go func() { _ = cmd.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			n.t.Errorf("node %d ignored SIGTERM", i)
			_ = cmd.Process.Kill()
			<-done
		}
		delete(n.procs, i)
	}
}

func (n *network) call(i int, method string, params ...any) (json.RawMessage, error) {
	if params == nil {
		params = []any{}
	}
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Post(n.rpc(i), "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var r struct {
		Result json.RawMessage
		Error  any
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	if r.Error != nil {
		return nil, fmt.Errorf("%v", r.Error)
	}
	return r.Result, nil
}

func (n *network) height(i int) uint64 {
	raw, err := n.call(i, "eth_blockNumber")
	if err != nil {
		return 0
	}
	h, _ := strconv.ParseUint(strings.Trim(string(raw), `"`), 0, 64)
	return h
}

func (n *network) waitHeight(i int, h uint64) {
	n.t.Helper()
	deadline := time.Now().Add(40 * time.Second)
	for n.height(i) < h {
		if time.Now().After(deadline) {
			n.t.Fatalf("node %d stuck at %d, want %d", i, n.height(i), h)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func freeBase(t *testing.T) int {
	for base := 28000; base < 60000; base += 137 {
		ok := true
		for i := 0; i < validators && ok; i++ {
			for p := range 5 {
				l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", base+10*i+p))
				if err != nil {
					ok = false
					break
				}
				l.Close()
			}
		}
		if ok {
			return base
		}
	}
	t.Fatal("no free ports")
	return 0
}

func build(t *testing.T, dir, name string) string {
	t.Helper()
	// Linking the node is slow. BLOCKPHARMA_BIN points at binaries already built.
	if bin := os.Getenv("BLOCKPHARMA_BIN"); bin != "" {
		path, err := filepath.Abs(filepath.Join(bin, name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
		return path
	}
	out := filepath.Join(dir, name)
	if msg, err := exec.Command("go", "build", "-o", out, "blockpharma/cmd/"+name).CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", name, err, msg)
	}
	return out
}

func setup(t *testing.T) *network {
	dir := t.TempDir()
	n := &network{t: t, dir: dir, base: freeBase(t), procs: map[int]*exec.Cmd{}}
	n.node, n.cli = build(t, dir, "blockpharmad"), build(t, dir, "bpharm")
	n.write("password", "correct horse\n")
	var keys []func()
	for _, k := range []string{"gov", "outsider", "makerA", "makerW", "distA", "distW", "pharmA", "pharmW", "docA", "docW", "labA", "labW"} {
		keys = append(keys, func() { n.run(k, "key", "new", n.path(k+".key"), "--light") })
	}
	n.parallel(keys...)
	out, err := exec.Command(n.node, "localnet-init", "--output", n.path("net"), "--home", n.path("unused"),
		"--validators", strconv.Itoa(validators), "--base-port", strconv.Itoa(n.base), "--block-time", "100ms",
		"--operator", n.addr("gov")).CombinedOutput()
	if err != nil {
		t.Fatalf("localnet-init: %v\n%s", err, out)
	}
	t.Cleanup(func() {
		for i := range validators {
			n.stop(i)
		}
		if t.Failed() {
			log, _ := os.ReadFile(n.path("node0.log"))
			t.Logf("end of node 0 log:\n%s", log[max(0, len(log)-3000):])
		}
	})
	for i := range validators {
		n.start(i)
	}
	n.waitHeight(0, 2)
	return n
}

func (n *network) addr(key string) string {
	return field(n.t, n.run(key, "key", "address", n.path(key+".key")), "address")
}

func TestNetwork(t *testing.T) {
	if testing.Short() {
		t.Skip("starts a real network")
	}
	defer func() {
		if r := recover(); r != nil && r != errStop {
			panic(r)
		}
	}()
	n := setup(t)

	// --- deployment, with claim windows short enough to run out in a test ---
	cfg := client.DefaultConfig()
	cfg.TreatmentFund = [20]byte{19: 0xfe}
	cfg.ResponseWindowSeconds, cfg.WithdrawalDelaySeconds, cfg.ChallengeWindowSeconds = 6, 2, 2
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	n.write("rules.json", string(raw))
	n.write("terms.md", "Members accept lab rulings.")
	n.write("record.json", `{"name":"Example Company","licence":"X-1"}`)
	n.write("patient.json", `{"name":"Pat Example","dob":"1970-01-01"}`)
	n.write("photo.txt", "broken seal")
	deploy := []string{"deploy", "--dev-token", "--config", "rules.json", "--terms", "terms.md"}
	n.run("gov", "fund", "gas", n.addr("outsider"))
	n.refused("does not have permission", "outsider", deploy...)
	n.run("gov", deploy...)

	// --- membership ---
	type member struct{ name, role, doses, bond string }
	members := []member{
		{"maker", "manufacturer", "100000", "60000"}, {"dist", "distributor", "100000", "60000"},
		{"pharm", "pharmacy", "1000", "5000"}, {"doc", "prescriber", "1000", "2500"}, {"lab", "lab", "0", "10000"},
	}
	id := map[string]string{}
	for _, m := range members {
		args := []string{"org", "admit", "--role", m.role, "--admin", n.addr(m.name + "A"), "--monthly-doses", m.doses, "--record", "record.json"}
		if m.role == "pharmacy" {
			args = append(args, "--facility", "retail")
		}
		id[m.name] = field(t, n.run("gov", args...), "org")
		n.run("gov", "fund", "gas", n.addr(m.name+"A"))
		n.run("gov", "fund", "gas", n.addr(m.name+"W"))
		if m.bond != "" {
			n.run("gov", "fund", "mint-dev-usd", n.addr(m.name+"A"), m.bond)
		}
	}
	var joins []func()
	for _, m := range members {
		joins = append(joins, func() {
			a, w, org := m.name+"A", m.name+"W", id[m.name]
			n.run(a, "org", "join", org)
			n.run(a, "worker", "invite", org, n.addr(w))
			n.run(w, "worker", "accept", org)
			if m.bond != "" {
				n.run(a, "bond", "deposit", org, m.bond)
			}
		})
	}
	n.parallel(joins...)

	// --- product moves and is dispensed; one validator is down throughout ---
	n.stop(3)
	const ndc = "00000-0001-01"
	out := n.run("makerW", "unit", "commission", "--ndc", ndc, "--doses", "100", "S1", "S2", "S3")
	var units []string
	for _, m := range regexp.MustCompile(`unit: (0x\w+)`).FindAllStringSubmatch(out, -1) {
		units = append(units, m[1])
	}
	if len(units) != 3 {
		t.Fatalf("want 3 units:\n%s", out)
	}
	good, bad := units[0], units[1]
	n.refused("NotCustodian", "distW", "unit", "sign-out", good, "--to", id["pharm"])
	n.run("makerW", append([]string{"unit", "sign-out", "--to", id["dist"]}, units...)...)
	n.run("distW", append([]string{"unit", "sign-in"}, units...)...)
	n.run("distW", "unit", "sign-out", good, bad, "--to", id["pharm"])
	n.run("pharmW", "unit", "sign-in", good)
	n.expect(n.run("gov", "org", "show", id["dist"]), "locked: 6\n")

	n.run("docW", "rx", "issue", "--pharmacy", id["pharm"], "--ndc", ndc, "--doses", "100", "--patient", "patient.json", "--out", "order.json")
	n.expect(n.run("pharmW", "rx", "verify", "order.json"), "remaining doses: 100")
	tampered, err := os.ReadFile(n.path("order.json"))
	if err != nil {
		t.Fatal(err)
	}
	n.write("swapped.json", strings.Replace(string(tampered), "Pat Example", "Someone Else", 1))
	n.refused("does not match its commitment", "pharmW", "unit", "dispense", good, "--order", "swapped.json")
	n.write("inflated.json", strings.Replace(string(tampered), `"doses": 100`, `"doses": 900`, 1))
	n.refused("BadSignature", "pharmW", "unit", "dispense", good, "--doses", "100", "--order", "inflated.json")
	n.run("pharmW", "unit", "dispense", good, "--order", "order.json")
	n.refused("WrongStatus", "pharmW", "unit", "dispense", good, "--order", "order.json")
	n.expect(n.run("gov", "unit", "show", good), "status: dispensed", "handler "+id["maker"]+" locked: 0")
	history := n.run("gov", "unit", "history", good)
	n.expect(history, "UnitCommissioned", "SignedOut", "SignedIn", "UnitDispensed")
	if strings.Contains(history, "Pat") {
		t.Fatal("patient details on the chain")
	}

	// --- a claim nobody contests: the last signer pays ---
	n.expect(n.run("pharmW", "report", "unit", bad, "--evidence", "photo.txt"), "case: 1", "accused: "+id["dist"])
	n.refused("UnitIsFrozen", "pharmW", "unit", "sign-in", bad)
	n.refused("WindowOpen", "pharmW", "report", "close", "1")
	n.run("distA", "bond", "request-withdrawal", id["dist"], "100")

	// --- a contested claim that the lab rejects ---
	n.expect(n.run("pharmW", "report", "volume", id["maker"], "--evidence", "photo.txt"), "case: 2")
	n.run("makerW", "report", "contest", "2")
	n.expect(n.run("gov", "report", "show", "2"), "lab: "+id["lab"]+" (attempt 1)")
	n.refused("NotAssignedLab", "distW", "report", "rule", "2", "--rejected", "--report", "photo.txt")
	n.run("labW", "report", "rule", "2", "--rejected", "--report", "photo.txt")
	n.expect(n.run("gov", "report", "show", "2"), "status: rejected", "stake lost: 250")

	deadline := time.Now().Add(20 * time.Second)
	for {
		out, err := n.try("pharmW", "report", "close", "1")
		if err == nil {
			break
		}
		if !strings.Contains(out, "WindowOpen") || time.Now().After(deadline) {
			t.Fatalf("close: %v\n%s", err, out)
		}
		time.Sleep(500 * time.Millisecond)
	}
	n.expect(n.run("gov", "report", "show", "1"), "status: upheld", "at fault: "+id["dist"], "penalty: 1000")
	n.expect(n.run("gov", "unit", "show", bad), "status: condemned")
	n.expect(n.run("gov", "org", "show", id["pharm"]), "bond: 5050\n") // 5000 - 250 + 300
	n.run("distA", "bond", "withdraw", id["dist"], n.addr("distA"))
	n.expect(n.run("gov", "org", "show", id["dist"]), "bond: 58900\n", "locked: 2\n")
	n.run("outsider", "bond", "pay-treatment-fund")

	// --- a lab retires a unit, and its bonds unlock after the challenge window ---
	old := units[2]
	n.expect(n.run("distW", "retirement", "request", old, "--evidence", "photo.txt"), "retirement: 1")
	n.expect(n.run("gov", "retirement", "show", "1"), "status: with a lab", "lab: "+id["lab"]+"\n")
	n.refused("NotAssignedLab", "distW", "retirement", "rule", "1", "--confirmed", "--report", "photo.txt")
	n.run("labW", "retirement", "rule", "1", "--confirmed", "--report", "photo.txt")
	n.expect(n.run("gov", "unit", "show", old), "status: retirement confirmed", "handler "+id["dist"]+" locked: 2")
	deadline = time.Now().Add(20 * time.Second)
	for {
		out, err := n.try("outsider", "retirement", "finalize", "1")
		if err == nil {
			break
		}
		if !strings.Contains(out, "TooEarly") || time.Now().After(deadline) {
			t.Fatalf("finalize: %v\n%s", err, out)
		}
		time.Sleep(500 * time.Millisecond)
	}
	n.expect(n.run("gov", "unit", "show", old), "status: retired", "handler "+id["dist"]+" locked: 0")
	n.expect(n.run("gov", "org", "show", id["lab"]), "bond: 10300\n") // two fees of 150

	// --- the stopped validator catches up and agrees ---
	n.start(3)
	target := n.height(0)
	n.waitHeight(3, target)
	var hashes [2]string
	for i, node := range []int{0, 3} {
		raw, err := n.call(node, "eth_getBlockByNumber", fmt.Sprintf("0x%x", target), false)
		if err != nil {
			t.Fatal(err)
		}
		var b struct{ Hash, StateRoot string }
		if err := json.Unmarshal(raw, &b); err != nil || b.Hash == "" {
			t.Fatal("bad block", err)
		}
		hashes[i] = b.Hash + b.StateRoot
	}
	if hashes[0] != hashes[1] {
		t.Fatalf("validators disagree: %v", hashes)
	}

	// --- state survives a full restart of a node ---
	n.stop(0)
	n.start(0)
	n.waitHeight(0, target)
	n.expect(n.run("gov", "unit", "show", good), "status: dispensed")

	// --- an exported genesis holds the contracts ---
	n.stop(2)
	export, err := exec.Command(n.node, "export", "--home", n.path("net", "node2")).Output()
	if err != nil || !bytes.Contains(export, []byte(`"accounts"`)) || !json.Valid(export[bytes.IndexByte(export, '{'):]) {
		t.Fatalf("export: %v, %d bytes", err, len(export))
	}
}
