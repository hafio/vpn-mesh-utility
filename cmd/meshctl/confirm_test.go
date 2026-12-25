package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/server/api"
	"github.com/hafio/vpn-mesh-utility/internal/server/store"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// node rm asks on a terminal and needs --yes without one; refused, the node
// stays (amendment A70).
func TestNodeRmAsks(t *testing.T) {
	data, _ := startAdmin(t)
	e, _, _ := testEnv(nil)
	add := func() {
		t.Helper()
		if code, out, errOut := runWith(e, "node", "add", "laptop", "--role", "spoke", "--data", data); code != exitOK {
			t.Fatalf("add: %d %s%s", code, out, errOut)
		}
	}
	listed := func() bool {
		t.Helper()
		code, out, errOut := runWith(e, "node", "list", "--data", data)
		if code != exitOK {
			t.Fatalf("list: %d %s", code, errOut)
		}
		return strings.Contains(out, "laptop")
	}
	add()
	for _, c := range []struct {
		name     string
		terminal bool
		answer   string
		code     int
		says     string
	}{
		{"no terminal", false, "y\n", exitUsage, "pass --yes"},
		{"no", true, "n\n", exitFailure, "nothing was changed"},
		{"enter", true, "\n", exitFailure, "nothing was changed"},
		{"end of input", true, "", exitFailure, "nothing was changed"},
		{"another word", true, "sure\n", exitFailure, "nothing was changed"},
	} {
		e.terminal = func() bool { return c.terminal }
		e.stdin = strings.NewReader(c.answer)
		code, out, errOut := runWith(e, "node", "rm", "laptop", "--data", data)
		if code != c.code || !strings.Contains(errOut, c.says) || !strings.Contains(errOut, "laptop") || strings.Contains(out, "removed") {
			t.Errorf("%s: %d\n%s%s", c.name, code, out, errOut)
		}
		if !listed() {
			t.Fatalf("%s: the removal was sent", c.name)
		}
	}

	e.terminal = func() bool { return true }
	e.stdin = strings.NewReader("y\n")
	code, out, errOut := runWith(e, "node", "rm", "laptop", "--data", data)
	if code != exitOK || !strings.Contains(out, "removed laptop") || !strings.Contains(errOut, "Remove laptop? [y/N]") || listed() {
		t.Fatalf("yes on a terminal: %d %s%s", code, out, errOut)
	}

	add()
	e.terminal = func() bool { return false }
	code, out, errOut = runWith(e, "node", "rm", "laptop", "--yes", "--data", data)
	if code != exitOK || !strings.Contains(out, "removed laptop") || errOut != "" || listed() {
		t.Fatalf("--yes: %d %s%s", code, out, errOut)
	}
}

// node token asks only for a node seen within api.RecentlySeen, as the node
// page does (amendments A50, A70); refused, the node stays enrolled.
func TestNodeTokenAsksForARunningNode(t *testing.T) {
	data, st := startAdmin(t)
	e, _, _ := testEnv(nil)
	if code, out, errOut := runWith(e, "node", "add", "laptop", "--role", "spoke", "--data", data); code != exitOK {
		t.Fatalf("add: %d %s%s", code, out, errOut)
	}
	key := byte(0)
	// running joins laptop with a fresh key and takes a heartbeat at
	// testfix.Epoch.
	running := func() {
		t.Helper()
		key++
		if err := st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
			n, err := tx.NodeByName("laptop")
			if err != nil {
				return err
			}
			n.Enrolled, n.WGPubKey, n.IdentityPubKey = true, testfix.WGKey(key), testfix.IdentityKeyB64(key)
			if err := tx.UpdateNode(n); err != nil {
				return err
			}
			return tx.RecordStatus(n.ID, store.StatusUpdate{AgentVersion: "v1.0.0", WGBackend: "kernel", StatusJSON: "{}"})
		}); err != nil {
			t.Fatal(err)
		}
	}
	enrolled := func() bool {
		t.Helper()
		code, out, errOut := runWith(e, "node", "show", "laptop", "--json", "--data", data)
		var d api.NodeDetail
		if code != exitOK || json.Unmarshal([]byte(out), &d) != nil {
			t.Fatalf("show: %d %s%s", code, out, errOut)
		}
		return d.Node.Enrolled
	}

	running()
	for _, c := range []struct {
		name     string
		terminal bool
		answer   string
		code     int
		says     string
	}{
		{"no terminal", false, "y\n", exitUsage, "pass --yes"},
		{"no", true, "no\n", exitFailure, "nothing was changed"},
	} {
		e.terminal = func() bool { return c.terminal }
		e.stdin = strings.NewReader(c.answer)
		code, out, errOut := runWith(e, "node", "token", "laptop", "--data", data)
		if code != c.code || !strings.Contains(errOut, c.says) || !strings.Contains(errOut, "laptop was seen") || strings.Contains(out, "join token") {
			t.Errorf("%s: %d\n%s%s", c.name, code, out, errOut)
		}
		if !enrolled() {
			t.Fatalf("%s: a token was issued", c.name)
		}
	}

	e.terminal = func() bool { return true }
	e.stdin = strings.NewReader("yes\n")
	if code, out, errOut := runWith(e, "node", "token", "laptop", "--data", data); code != exitOK || !strings.Contains(out, "join token") || enrolled() {
		t.Fatalf("yes on a terminal: %d %s%s", code, out, errOut)
	}

	running()
	e.terminal = func() bool { return false }
	if code, out, errOut := runWith(e, "node", "token", "laptop", "--yes", "--data", data); code != exitOK || !strings.Contains(out, "join token") {
		t.Fatalf("--yes: %d %s%s", code, out, errOut)
	}

	// Silent for longer than api.RecentlySeen: nothing to ask.
	running()
	e.now = func() time.Time { return testfix.Epoch.Add(api.RecentlySeen) }
	if code, out, errOut := runWith(e, "node", "token", "laptop", "--data", data); code != exitOK || !strings.Contains(out, "join token") {
		t.Fatalf("a silent node: %d %s%s", code, out, errOut)
	}
}

// Ctrl-C ends the question: main catches the signal, so the read alone would
// not return (amendment A70).
func TestConfirmEndsWhenInterrupted(t *testing.T) {
	e, _, _ := testEnv(nil)
	in, w := io.Pipe()
	t.Cleanup(func() { _ = w.Close() })
	e.stdin, e.terminal = in, func() bool { return true }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := confirm(ctx, e, "removing x cuts it off", "Remove x?")
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "nothing was changed") {
		t.Fatalf("an interrupted question = %v", err)
	}
}
