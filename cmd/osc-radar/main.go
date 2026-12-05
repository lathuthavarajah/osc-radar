// Command osc-radar finds open source issues worth picking up.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
)

const usage = `osc-radar finds open source issues worth picking up.

usage:
  osc-radar repo <owner/name> [flags]   how open a repo is to outside contributors
  osc-radar issues <owner/name> [flags] unclaimed issues, best picks first
  osc-radar org <owner> [flags]         compare an org's active repos

run "osc-radar <command> -h" for a command's flags.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "issues":
		err = runIssues(ctx, os.Args[2:])
	case "org":
		err = runOrg(ctx, os.Args[2:])
	case "repo":
		err = runRepo(ctx, os.Args[2:])
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "osc-radar:", err)
		os.Exit(1)
	}
}
