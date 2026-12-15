// Package iface reads the host interface table and provides small pure
// helpers so filtering, sorting and formatting can be tested offline.
package iface

import (
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"
)

// Interface is a flattened view of a single network interface.
type Interface struct {
	Name  string   `json:"name"`
	Index int      `json:"index"`
	MTU   int      `json:"mtu"`
	Up    bool     `json:"up"`
	Addrs []string `json:"addrs"`
}

// ErrNoInterfaces reports a host that returned an empty interface table.
var ErrNoInterfaces = errors.New("no interfaces reported")

// List reads the kernel interface table and annotates each entry with its
// addresses in CIDR form. When upOnly is set, down interfaces are dropped.
func List(upOnly bool) ([]Interface, error) {
	raw, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("interfaces: %w", err)
	}
	if len(raw) == 0 {
		return nil, ErrNoInterfaces
	}
	out := make([]Interface, 0, len(raw))
	for _, ni := range raw {
		addrs, err := ni.Addrs()
		if err != nil {
			return nil, fmt.Errorf("addrs %s: %w", ni.Name, err)
		}
		out = append(out, Interface{
			Name:  ni.Name,
			Index: ni.Index,
			MTU:   ni.MTU,
			Up:    ni.Flags&net.FlagUp != 0,
			Addrs: FormatAddrs(addrs),
		})
	}
	Sort(out)
	if upOnly {
		out = FilterUp(out)
	}
	return out, nil
}

// FormatAddrs converts addresses to CIDR text and sorts them so repeated
// runs produce identical output.
func FormatAddrs(addrs []net.Addr) []string {
	out := make([]string, 0, len(addrs))
	for _, a := range addrs {
		switch v := a.(type) {
		case *net.IPNet:
			out = append(out, v.String())
		case *net.IPAddr:
			out = append(out, v.String())
		default:
			out = append(out, a.String())
		}
	}
	sort.Strings(out)
	return out
}

// FilterUp keeps the interfaces the kernel currently reports as up.
func FilterUp(list []Interface) []Interface {
	out := make([]Interface, 0, len(list))
	for _, it := range list {
		if it.Up {
			out = append(out, it)
		}
	}
	return out
}

// Sort orders interfaces by index and then by name; the sort is stable so
// duplicate indexes keep their relative order.
func Sort(list []Interface) {
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Index == list[j].Index {
			return list[i].Name < list[j].Name
		}
		return list[i].Index < list[j].Index
	})
}

// JoinAddrs renders an address list for a single table cell.
func JoinAddrs(addrs []string) string {
	if len(addrs) == 0 {
		return "-"
	}
	return strings.Join(addrs, ", ")
}
