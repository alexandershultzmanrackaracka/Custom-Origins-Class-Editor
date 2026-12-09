package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func put(t *testing.T, p string, b []byte) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
}
func TestDiscoverGame(t *testing.T) {
	root := t.TempDir()
	g := filepath.Join(root, "Game")
	m := filepath.Join(g, "msg", "engus")
	put(t, filepath.Join(g, "regulation.bin"), nil)
	put(t, filepath.Join(g, "oo2core_6_win64.dll"), nil)
	for _, n := range []string{"item_dlc02.msgbnd.dcx", "item.msgbnd.dcx", "item_dlc01.msgbnd", "item.msgbnd"} {
		put(t, filepath.Join(m, n), nil)
	}
	for _, p := range []string{root, g} {
		f, e := discoverGame(p)
		if e != nil {
			t.Fatal(e)
		}
		if f.Root != g || len(f.Missing) != 0 || f.Oodle == "" || !reflect.DeepEqual(f.Messages, []string{filepath.Join(m, "item.msgbnd.dcx"), filepath.Join(m, "item_dlc01.msgbnd"), filepath.Join(m, "item_dlc02.msgbnd.dcx")}) {
			t.Fatal(f)
		}
	}
}
func TestPackedAndMissing(t *testing.T) {
	g := t.TempDir()
	put(t, filepath.Join(g, "regulation.bin"), nil)
	put(t, filepath.Join(g, "Data0.bhd"), nil)
	put(t, filepath.Join(g, "backup", "msg", "engus", "item.msgbnd.dcx"), nil)
	f, e := discoverGame(g)
	if e != nil || !f.Packed || len(f.Messages) != 0 || len(f.Missing) != 4 {
		t.Fatal(f, e)
	}
	if !strings.Contains(discoverySummary(f, gameDatabase{}), "searched in BHD/BDT") {
		t.Fatal("missing packed diagnostic")
	}
	if _, e := discoverGame(t.TempDir()); e == nil {
		t.Fatal("invalid directory accepted")
	}
}
func TestFolderLoadRealReg(t *testing.T) {
	p := os.Getenv("REG_TEST")
	if p == "" {
		t.Skip("REG_TEST not set")
	}
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	g := t.TempDir()
	put(t, filepath.Join(g, "regulation.bin"), b)
	m := filepath.Join(g, "msg", "engus")
	put(t, filepath.Join(m, "item.msgbnd"), fakeBinder("WeaponName.fmg", fakeFMG()))
	put(t, filepath.Join(m, "item_dlc01.msgbnd.dcx"), []byte("bad"))
	put(t, filepath.Join(m, "item_dlc02.msgbnd"), fakeBinder("WeaponName_dlc02.fmg", fakeFMG()))
	f, e := discoverGame(g)
	if e != nil {
		t.Fatal(e)
	}
	d, e := readGameFiles(f)
	if e != nil || len(d.Items) != 7277 || len(d.Loaded) != 2 || len(d.Failures) != 1 || d.Names["Weapon"][100].Source != "item_dlc02.msgbnd / WeaponName_dlc02.fmg" {
		t.Fatal(len(d.Items), d.Loaded, d.Failures, e)
	}
}
