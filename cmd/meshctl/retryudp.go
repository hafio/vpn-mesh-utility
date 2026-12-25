package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/hafio/vpn-mesh-utility/internal/server/api"
)

func setupNodeRetryUDP(fs *flag.FlagSet, e *env) action {
	client, asJSON := adminFlags(fs, e)
	return func(ctx context.Context, args []string) error {
		name, err := nodeName(args)
		if err != nil {
			return err
		}
		res, err := client().RetryUDP(ctx, name)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(e.stdout, res)
		}
		printRetry(e.stdout, res)
		return nil
	}
}

// printRetry says which agents were asked to try UDP again, with which hubs
// (amendment A60).
func printRetry(w io.Writer, res api.UDPRetryResult) {
	for _, a := range res.Asked {
		if a.Reached {
			fmt.Fprintf(w, "asked %s to try UDP again with %s\n", a.Node, strings.Join(a.Hubs, ", "))
		} else {
			fmt.Fprintf(w, "%s is not connected to the control plane, so it was not asked; it tries UDP again by itself (meshctl mesh set --udp-retry)\n", a.Node)
		}
	}
}
