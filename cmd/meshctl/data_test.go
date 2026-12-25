package main

import (
	"errors"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/server"
)

// Every control plane command's --data is MESHCTL_DATA, else /data
// (amendment A70).
func TestControlDataDefault(t *testing.T) {
	setups := map[string]func(*flag.FlagSet, *env) action{
		"control": setupControl, "export": setupExport, "import": setupImport, "node list": setupNodeList,
		"node rm": nodeAction("rm"), "mesh list": setupMeshList, "user add": setupUserAdd, "user grant": setupUserGrant(true),
		"user list": setupUserList, "user passwd": setupUser(passwdUser),
	}
	for _, c := range []struct {
		vars map[string]string
		want string
	}{
		{nil, "/data"},
		{map[string]string{"MESHCTL_DATA": "/srv/mesh"}, "/srv/mesh"},
	} {
		for name, setup := range setups {
			e, _, _ := testEnv(c.vars)
			set := flag.NewFlagSet(name, flag.ContinueOnError)
			setup(set, e)
			if f := set.Lookup("data"); f == nil || f.DefValue != c.want {
				t.Errorf("%s with %v: --data = %+v, want the default %s", name, c.vars, f, c.want)
			}
		}
	}
}

// The commands use the directory MESHCTL_DATA names, and --data wins over it.
func TestDataFlagWinsOverTheEnvironment(t *testing.T) {
	served, _ := startAdmin(t)
	other := shortDir(t)
	for _, args := range [][]string{{"user", "list"}, {"node", "list"}, {"export"}} {
		e, _, _ := testEnv(map[string]string{"MESHCTL_DATA": served})
		if code, _, errOut := runWith(e, args...); code != exitOK {
			t.Errorf("%v from MESHCTL_DATA: %d %s", args, code, errOut)
		}
		if code, _, errOut := runWith(e, append(args, "--data", other)...); code != exitFailure || !strings.Contains(errOut, other) {
			t.Errorf("%v --data must win: %d %s", args, code, errOut)
		}
		e, _, _ = testEnv(map[string]string{"MESHCTL_DATA": other})
		if code, _, errOut := runWith(e, append(args, "--data", served)...); code != exitOK {
			t.Errorf("%v --data over MESHCTL_DATA: %d %s", args, code, errOut)
		}
	}
}

// A user command on a directory without a database is refused before it asks
// for a password, and creates none (amendment A70).
func TestUserCommandsRefuseADirWithoutADatabase(t *testing.T) {
	for _, args := range [][]string{
		{"user", "add", "admin"},
		{"user", "grant", "admin", "--admin"},
		{"user", "revoke", "admin", "--admin"},
		{"user", "passwd", "admin"},
		{"user", "reset-totp", "admin"},
		{"user", "list"},
	} {
		for _, fromEnv := range []bool{true, false} {
			data := shortDir(t)
			vars, argv := map[string]string{"MESHCTL_DATA": data}, args
			if !fromEnv {
				vars, argv = nil, append(append([]string{}, args...), "--data", data)
			}
			e, _, _ := testEnv(vars)
			asked := false
			e.password = func(string) (string, error) {
				asked = true
				return "correct horse battery", nil
			}
			code, _, errOut := runWith(e, argv...)
			if code != exitFailure || !strings.Contains(errOut, data+" holds no "+server.DBFile) || !strings.Contains(errOut, "--data or MESHCTL_DATA") || asked {
				t.Errorf("%v: %d, asked %v: %s", argv, code, asked, errOut)
			}
			if _, err := os.Stat(filepath.Join(data, server.DBFile)); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%v left a database: %v", argv, err)
			}
		}
	}
}
