package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func fakeFMG() []byte {
	b := make([]byte, 104)
	b[2] = 2
	b[8] = 1
	le.PutUint32(b[4:], 104)
	le.PutUint32(b[12:], 1)
	le.PutUint32(b[16:], 2)
	le.PutUint32(b[20:], 255)
	le.PutUint64(b[24:], 56)
	le.PutUint32(b[44:], 100)
	le.PutUint32(b[48:], 101)
	le.PutUint64(b[56:], 72)
	le.PutUint64(b[64:], 88)
	for i, v := range utf16.Encode([]rune("Sword")) {
		le.PutUint16(b[72+i*2:], v)
	}
	for i, v := range utf16.Encode([]rune("Shield")) {
		le.PutUint16(b[88+i*2:], v)
	}
	return b
}
func fakeBinder(name string, p []byte) []byte {
	n := utf16.Encode([]rune(name))
	o := 100 + len(n)*2 + 2
	b := make([]byte, o+len(p))
	copy(b, "BND4")
	b[48] = 1
	le.PutUint32(b[12:], 1)
	le.PutUint64(b[32:], 36)
	le.PutUint64(b[72:], uint64(len(p)))
	le.PutUint64(b[80:], uint64(len(p)))
	le.PutUint32(b[88:], uint32(o))
	le.PutUint32(b[96:], 100)
	for i, v := range n {
		le.PutUint16(b[100+i*2:], v)
	}
	copy(b[o:], p)
	return b
}
func TestFMG(t *testing.T) {
	b := fakeFMG()
	m, e := fmg(b)
	if e != nil || m[100] != "Sword" || m[101] != "Shield" {
		t.Fatal(m, e)
	}
	b[64] = 255
	if _, e = fmg(b); e == nil {
		t.Fatal("bad offset accepted")
	}
}
func TestNames(t *testing.T) {
	p := filepath.Join(t.TempDir(), "item_dlc02.msgbnd")
	if e := os.WriteFile(p, fakeBinder(`N:\GR\msg\WeaponName_dlc02.fmg`, fakeFMG()), 0600); e != nil {
		t.Fatal(e)
	}
	n, e := loadNames(p)
	if e != nil {
		t.Fatal(e)
	}
	a := []Item{{Category: "Weapon", ID: 100}, {Category: "Goods", ID: 100}, {Category: "Weapon", ID: 101}}
	if applyNames(a, n) != 2 || a[0].Name != "Sword" || a[1].Name != "" {
		t.Fatal(a)
	}
	if len(search(a, "shield", "Weapon", true)) != 1 || len(search(a, "100", "All", false)) != 2 || len(search(a, "100", "All", true)) != 1 {
		t.Fatal("search")
	}
	if !strings.Contains(a[0].NameSource, "WeaponName_dlc02") {
		t.Fatal(a)
	}
}
func TestRegulation(t *testing.T) {
	p := os.Getenv("REG_TEST")
	if p == "" {
		t.Skip("REG_TEST not set")
	}
	a, e := regulation(p)
	if e != nil {
		t.Fatal(e)
	}
	m := map[string]int{}
	for _, v := range a {
		m[v.Category]++
	}
	want := map[string]int{"Weapon": 3636, "Armor": 838, "Talisman": 157, "Goods": 2329, "Spell": 317}
	for k, n := range want {
		if m[k] != n {
			t.Fatalf("%s %d != %d", k, m[k], n)
		}
	}
	for _, id := range []int32{18080000, 32080000, 34000000} {
		ok := false
		for _, v := range a {
			if v.Category == "Weapon" && v.ID == id {
				ok = true
			}
		}
		if !ok {
			t.Fatal("missing weapon", id)
		}
	}
}
func TestTruncation(t *testing.T) {
	b := fakeBinder("GoodsName.fmg", fakeFMG())
	for i := 0; i < len(b); i++ {
		_, _ = binder(b[:i])
	}
	b = fakeFMG()
	for i := 0; i < len(b); i++ {
		_, _ = fmg(b[:i])
	}
	d := make([]byte, 76)
	copy(d, "DCX\x00")
	copy(d[24:], "DCS\x00")
	copy(d[36:], "DCP\x00")
	copy(d[68:], "DCA\x00")
	binary.BigEndian.PutUint32(d[28:], 0xffffffff)
	if _, e := dcx(d); e == nil {
		t.Fatal("large allocation accepted")
	}
}
