package iface

import (
	"net"
	"testing"
)

func cidr(t *testing.T, s string) *net.IPNet {
	t.Helper()
	_, n, err := net.ParseCIDR(s)
	if err != nil {
		t.Fatalf("parse cidr %q: %v", s, err)
	}
	return n
}

func TestFormatAddrsNormalisesAndSorts(t *testing.T) {
	addrs := []net.Addr{
		cidr(t, "2001:db8::1/64"),
		cidr(t, "10.0.0.5/8"),
	}
	got := FormatAddrs(addrs)
	if len(got) != 2 {
		t.Fatalf("want 2 addresses, got %d", len(got))
	}
	if got[0] != "10.0.0.0/8" || got[1] != "2001:db8::/64" {
		t.Fatalf("unexpected order: %v", got)
	}
}

func TestFormatAddrsEmpty(t *testing.T) {
	if got := FormatAddrs(nil); len(got) != 0 {
		t.Fatalf("want empty slice, got %v", got)
	}
}

func TestFilterUpDropsDownInterfaces(t *testing.T) {
	list := []Interface{
		{Name: "lo", Index: 1, Up: true},
		{Name: "tun0", Index: 7, Up: false},
	}
	got := FilterUp(list)
	if len(got) != 1 || got[0].Name != "lo" {
		t.Fatalf("unexpected filter result: %v", got)
	}
}

func TestFilterUpKeepsOrder(t *testing.T) {
	list := []Interface{
		{Name: "eth0", Index: 2, Up: true},
		{Name: "lo", Index: 1, Up: true},
	}
	got := FilterUp(list)
	if len(got) != 2 || got[0].Name != "eth0" || got[1].Name != "lo" {
		t.Fatalf("filter reordered input: %v", got)
	}
}

func TestSortUsesIndexThenName(t *testing.T) {
	list := []Interface{
		{Name: "eth1", Index: 3},
		{Name: "eth0", Index: 2},
		{Name: "veth9", Index: 3},
	}
	Sort(list)
	want := []string{"eth0", "eth1", "veth9"}
	for i, name := range want {
		if list[i].Name != name {
			t.Fatalf("position %d: want %s, got %s", i, name, list[i].Name)
		}
	}
}

func TestJoinAddrsFallsBackToDash(t *testing.T) {
	if got := JoinAddrs(nil); got != "-" {
		t.Fatalf("want dash, got %q", got)
	}
	if got := JoinAddrs([]string{"127.0.0.1/8"}); got != "127.0.0.1/8" {
		t.Fatalf("unexpected join: %q", got)
	}
}
