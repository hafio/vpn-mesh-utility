package apply_test

import (
	"context"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/agent/apply"
	"github.com/hafio/vpn-mesh-utility/internal/agent/wg"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// A hub the node has one way to is in the log once when it falls silent and
// once when it is heard again, by name and with whether it is the exit; no
// heartbeat and no re-apply repeats it, and a hub with another way is moved,
// not logged.
func TestSilentHubIsLoggedOnce(t *testing.T) {
	r := newRig(t)
	now := testfix.Epoch
	var logs strings.Builder
	e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, Iface: "wg0", Key: r.key,
		Log: slog.New(slog.NewTextHandler(&logs, nil)), Now: func() time.Time { return now }})
	cfg := testfix.DualSpokeConfig("vps-3") // only vps-2 has another way
	cfg.HubKeepalive = proto.DefaultKeepalive
	reapply := func() {
		t.Helper()
		if _, err := e.Apply(context.Background(), cfg); err != nil {
			t.Fatal(err)
		}
	}
	reapply()

	rx := map[string]int64{}
	line := regexp.MustCompile(`level=(\w+) .* hub=(\S+) endpoint=\S+ exit=(\w+)`)
	// heartbeat has the heard hubs send, then runs Failover; want is what the
	// log got since the last one, sorted.
	heartbeat := func(after time.Duration, heard []string, want ...string) string {
		t.Helper()
		now = now.Add(after)
		r.h.Stats = nil
		for _, n := range []testfix.Node{testfix.VPS1, testfix.VPS2, testfix.VPS3} {
			if slices.Contains(heard, n.Name) {
				rx[n.Name] += 32
			}
			k, _ := wg.ParseKey(testfix.WGKey(n.Key))
			r.h.Stats = append(r.h.Stats, wg.PeerStats{PublicKey: k, RxBytes: rx[n.Name]})
		}
		if _, err := e.Failover(); err != nil {
			t.Fatal(err)
		}
		out := logs.String()
		logs.Reset()
		var got []string
		for _, m := range line.FindAllStringSubmatch(out, -1) {
			got = append(got, m[1]+" "+m[2]+" exit="+m[3])
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("%s later: logged %q, want %q", after, got, want)
		}
		return out
	}
	heartbeat(0, nil)
	heartbeat(38*time.Second, nil)
	out := heartbeat(time.Second, nil, "WARN vps-1 exit=false", "WARN vps-3 exit=true")
	for _, want := range []string{"a hub is silent and there is no other way", "the exit hub is silent", "`meshctl exit off`"} {
		if !strings.Contains(out, want) {
			t.Errorf("the log lacks %q:\n%s", want, out)
		}
	}
	heartbeat(20*time.Second, nil)
	reapply()
	heartbeat(20*time.Second, nil)
	out = heartbeat(20*time.Second, []string{"vps-3"}, "INFO vps-3 exit=true")
	if !strings.Contains(out, "heard again") {
		t.Errorf("the log does not say it is heard again:\n%s", out)
	}
	heartbeat(20*time.Second, []string{"vps-3"})
	heartbeat(20*time.Second, []string{"vps-1", "vps-3"}, "INFO vps-1 exit=false")
	// Silent again is logged again.
	heartbeat(38*time.Second, []string{"vps-1"})
	heartbeat(time.Second, nil, "WARN vps-3 exit=true")
	heartbeat(20*time.Second, []string{"vps-1"})

	// A silent hub that becomes the exit is logged once more, as the exit.
	heartbeat(39*time.Second, nil, "WARN vps-1 exit=false")
	cfg = testfix.DualSpokeConfig("vps-1")
	cfg.HubKeepalive = proto.DefaultKeepalive
	reapply()
	heartbeat(20*time.Second, nil, "WARN vps-1 exit=true")
	heartbeat(20*time.Second, nil)
}
