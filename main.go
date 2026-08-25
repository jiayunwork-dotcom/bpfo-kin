package main

import (
	"fmt"
	"net/http"
	"os"

	"bpfo-kin/internal/cli"
	"bpfo-kin/internal/server"
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "-http" || args[0] == "--http") {
		addr := ":8080"
		if len(args) > 1 {
			addr = args[1]
		}
		fmt.Printf("bpfo-kin HTTP service on %s (GET /health, POST /api/freqs)\n", addr)
		if err := server.ListenAndServe(addr); err != nil && err != http.ErrServerClosed {
			fmt.Fprintln(os.Stderr, "bpfo-kin:", err)
			os.Exit(1)
		}
		return
	}
	app := cli.NewApp(os.Stdin, os.Stdout, os.Stderr)
	os.Exit(app.Run(args))
}
