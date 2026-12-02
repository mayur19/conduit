// Command conduit checks and runs mapping programs and serves the UI.
//
//	conduit check FILE...
//	conduit run FLOW.cdt [-in FILE] [-out FILE] [-workers N]
//	conduit serve [-addr 127.0.0.1:7340] [-web web]
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"conduit/internal/api"
	"conduit/internal/compile"
	"conduit/internal/flow"
	"conduit/internal/frontend"
	"conduit/internal/notimpl"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "check":
		os.Exit(check(os.Args[2:]))
	case "run":
		os.Exit(run(os.Args[2:]))
	case "serve":
		serve(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: conduit check FILE... | run FLOW.cdt [flags] | serve [flags]")
	os.Exit(2)
}

func check(files []string) int {
	status := 0
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			status = 2
			continue
		}
		res, err := frontend.Check(src)
		switch {
		case err != nil:
			fmt.Printf("%s: %v\n", path, err)
			status = max(status, 3)
		case res.Diag != nil:
			fmt.Printf("%s:%s\n", path, res.Diag)
			status = max(status, 1)
		default:
			fmt.Printf("%s: ok\n", path)
		}
	}
	return status
}

func run(args []string) int {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	in := fs.String("in", "", "input file (default: the path in the read step)")
	out := fs.String("out", "", "output file (default: the path in the write step)")
	workers := fs.Int("workers", 0, "worker threads (default: the flow's parallel setting)")
	fs.Parse(args)
	if fs.NArg() != 1 {
		usage()
	}
	src, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	err = runFlow(src, fs.Arg(0), flow.Options{Input: *in, Output: *out, Workers: *workers})
	if err != nil {
		fmt.Fprintln(os.Stderr, "conduit:", err)
		if notimpl.Is(err) {
			return 3
		}
		return 1
	}
	return 0
}

func runFlow(src []byte, path string, opt flow.Options) error {
	res, err := frontend.Check(src)
	if err != nil {
		return err
	}
	if res.Diag != nil {
		return fmt.Errorf("%s:%v", path, res.Diag)
	}
	prog, err := compile.Compile(res.File, res.Info)
	if err != nil {
		return err
	}
	_, err = flow.Run(context.Background(), prog, opt)
	return err
}

func serve(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:7340", "listen address")
	web := fs.String("web", "web", "directory with the UI (index.html, dist/)")
	fs.Parse(args)
	logger := log.New(os.Stderr, "conduit ", log.LstdFlags)
	srv := &http.Server{Addr: *addr, Handler: api.New(*web, logger).Handler(), ReadHeaderTimeout: 5 * time.Second}
	logger.Printf("listening on http://%s", *addr)
	logger.Fatal(srv.ListenAndServe())
}
