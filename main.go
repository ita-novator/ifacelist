// Command ifacelist prints the host interface table.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/ita-novator/ifacelist/internal/iface"
	"github.com/ita-novator/ifacelist/internal/server"
	"github.com/ita-novator/ifacelist/internal/table"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ifacelist:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("ifacelist", flag.ContinueOnError)
	upOnly := fs.Bool("up-only", false, "list only interfaces flagged up")
	asJSON := fs.Bool("json", false, "emit a JSON array instead of a table")
	listen := fs.String("listen", "", "serve /interfaces on this address")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *listen != "" {
		fmt.Fprintf(os.Stderr, "serving /interfaces on %s\n", *listen)
		return http.ListenAndServe(*listen, server.Handler(*upOnly))
	}
	list, err := iface.List(*upOnly)
	if err != nil {
		return err
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(list)
	}
	return table.Render(os.Stdout, list)
}
