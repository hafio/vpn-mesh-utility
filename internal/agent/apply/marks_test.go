package apply_test

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/agent/apply"
	"github.com/hafio/vpn-mesh-utility/internal/agent/exitmode"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// exitState is how many of exit mode's rules slot 0 has on the host, and the
// state of its mark table.
func (r *rig) exitState() (int, exitmode.MarkState) {
	rules, _ := r.p.Rules()
	marks, _ := r.p.Marks(0)
	return len(rules), marks
}

// The mark table is on the host as long as exit mode's rules are (amendment
// A67): with an exit and not without one, put back by the drift check, kept
// at a stop, and taken by a teardown and by the first apply without an exit
// after an agent that was killed.
func TestMarkTableGoesWithTheRules(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	want := func(when string, rules int, marks exitmode.MarkState) {
		t.Helper()
		if n, m := r.exitState(); n != rules || m != marks {
			t.Fatalf("%s: %d rules, mark table %d; want %d, %d", when, n, m, rules, marks)
		}
	}
	run := func(exit string) apply.Result {
		t.Helper()
		res, err := r.e.Apply(ctx, testfix.SpokeConfig(exit))
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	run("")
	want("no exit", 0, exitmode.MarksNone)
	run("vps-2")
	want("an exit", 4, exitmode.MarksReady)
	if res := run("vps-2"); res.Changes != 0 {
		t.Fatalf("the same config again = %+v", res)
	}
	r.p.InstallMarks(0, exitmode.MarksNone) // `nft flush ruleset`
	if res, err := r.e.Reassert(ctx, testfix.SpokeConfig("vps-2")); err != nil || res.Changes != 1 {
		t.Fatalf("the drift check = %+v, %v", res, err)
	}
	want("the drift check", 4, exitmode.MarksReady)
	r.e.Close(ctx)
	want("a stop", 4, exitmode.MarksReady)

	r.e = apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, Iface: "wg0", Key: r.key})
	run("")
	want("another agent without an exit", 0, exitmode.MarksNone)
	run("vps-3")
	if _, err := r.e.Teardown(ctx, nil); err != nil {
		t.Fatal(err)
	}
	want("a teardown", 0, exitmode.MarksNone)

	// One that cannot be removed is a teardown's failure, and stops nothing.
	run("vps-3")
	r.p.Fail, r.p.FailOn = errors.New("device busy"), "DelMarks"
	if _, err := r.e.Teardown(ctx, nil); !failed(err, apply.StepExit) || !strings.Contains(err.Error(), "device busy") {
		t.Fatalf("Teardown = %v", err)
	}
	want("a failed teardown", 0, exitmode.MarksReady)
	if l, _ := r.h.Link("wg0"); l.Exists {
		t.Fatal("the interface stayed")
	}
}

// A host that takes no mark table (amendment A67): under strict reverse path
// filtering the exit step is refused with what to do, no rule is added and
// the steps after it do not run, but the tunnel is up and the config without
// an exit applies; otherwise exit mode works as it did, not degraded, and the
// log says so once until the table is there.
func TestExitModeOnAHostWithoutTheMarkTable(t *testing.T) {
	ctx, refused := context.Background(), errors.New("operation not supported")
	r := newRig(t)
	r.p.Uplink, r.p.RPFilter, r.p.Fail, r.p.FailOn = "eth0", 1, refused, "AddMarks"
	_, err := r.e.Apply(ctx, testfix.SpokeConfig("vps-2"))
	if !isStep(err, apply.StepExit) || !errors.Is(err, refused) || !strings.Contains(err.Error(), "eth0") || !strings.Contains(err.Error(), "rp_filter=2") {
		t.Fatalf("strict filtering: Apply = %v", err)
	}
	if n, m := r.exitState(); n != 0 || m != exitmode.MarksNone || len(r.p.Calls) != 0 || r.s.Writes != 0 {
		t.Fatalf("strict filtering: %d rules, mark table %d, calls %q, %d sysctls", n, m, r.p.Calls, r.s.Writes)
	}
	if dev, ok := r.h.DeviceOf("wg0"); !ok || len(dev.Peers) != 3 {
		t.Fatal("strict filtering: the tunnel is not up")
	}
	if _, err := r.e.Apply(ctx, testfix.SpokeConfig("")); err != nil {
		t.Fatalf("strict filtering, no exit: %v", err)
	}

	var logs strings.Builder
	e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, Iface: "wg0", Key: r.key,
		Log: slog.New(slog.NewTextHandler(&logs, nil))})
	r.p.RPFilter = 2
	run := func(when string, rules, warned int) {
		t.Helper()
		res, err := e.Apply(ctx, testfix.SpokeConfig("vps-2"))
		if err != nil || len(res.Degraded) != 0 || len(res.Errors) != 0 {
			t.Fatalf("%s: Apply = %+v, %v", when, res, err)
		}
		n, _ := r.exitState()
		if got := strings.Count(logs.String(), "level=WARN"); n != rules || got != warned {
			t.Fatalf("%s: %d rules, %d warnings; want %d, %d:\n%s", when, n, got, rules, warned, logs.String())
		}
	}
	run("loose filtering", 4, 1)
	run("again", 4, 1)
	if !strings.Contains(logs.String(), "operation not supported") || r.s.Values[proto.SysctlSrcValidMark] != "1" {
		t.Fatalf("sysctls %v, log:\n%s", r.s.Values, logs.String())
	}
	r.p.Fail = nil
	run("with the table", 4, 1)
	r.p.InstallMarks(0, exitmode.MarksNone)
	r.p.Fail = refused
	run("without it again", 4, 2)

	// Beside a kernel without IPv6 policy routing the apply is degraded for
	// that alone.
	r.p.V6Unrouted = true
	res, err := e.Apply(ctx, testfix.SpokeConfig("vps-2"))
	if err != nil || !slices.Equal(res.Degraded, []string{apply.StepExit}) || !strings.Contains(res.Errors[0], "IPv4 only") {
		t.Fatalf("without IPv6 policy routing: %+v, %v", res, err)
	}
}
