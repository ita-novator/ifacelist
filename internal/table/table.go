// Package table renders interface rows as an aligned plain-text table.
package table

import (
	"fmt"
	"io"

	"github.com/ita-novator/ifacelist/internal/iface"
)

const rowFormat = "%-12s %6s %-4s %s\n"

// Render writes a header and one row per interface to w. The column order
// is fixed so the output can be diffed between runs.
func Render(w io.Writer, list []iface.Interface) error {
	if _, err := fmt.Fprintf(w, rowFormat, "NAME", "MTU", "UP", "ADDRESSES"); err != nil {
		return err
	}
	for _, it := range list {
		up := "no"
		if it.Up {
			up = "yes"
		}
		mtu := fmt.Sprint(it.MTU)
		if _, err := fmt.Fprintf(w, rowFormat, it.Name, mtu, up, iface.JoinAddrs(it.Addrs)); err != nil {
			return err
		}
	}
	return nil
}
