package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixtureZIP(t *testing.T, entries map[string][]byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "Overhaul.zip")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for n, b := range entries {
		w, e := z.Create(n)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(b); e != nil {
			t.Fatal(e)
		}
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	f.Close()
	return p
}
func TestZIPStage(t *testing.T) {
	p := fixtureZIP(t, map[string][]byte{"My Mod/Game/REGULATION.BIN": {1}, "My Mod/msg/engus/item_dlc02.msgbnd.dcx": {2}, "My Mod/msg/frafr/item.msgbnd.dcx": {3}, "My Mod/menu/lo/01_common.tpf.dcx": {4}, "../regulation.bin": {5}, "oo2core_6_win64.dll": {6}})
	root := t.TempDir()
	m, e := stageZIP(p, root, io.Discard)
	if e != nil || len(m) != 3 {
		t.Fatal(m, e)
	}
	for k := range m {
		if _, e = os.Stat(filepath.Join(root, filepath.FromSlash(k))); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = os.Stat(filepath.Join(root, "oo2core_6_win64.dll")); !os.IsNotExist(e) {
		t.Fatal("archive DLL was extracted")
	}
}
func TestZIPAmbiguity(t *testing.T) {
	for _, m := range []map[string][]byte{{"a/regulation.bin": {1}, "b/regulation.bin": {2}}, {"regulation.bin": {1}, "item.msgbnd": {2}, "item.msgbnd.dcx": {3}}, {"x.txt": {1}}} {
		if _, e := stageZIP(fixtureZIP(t, m), t.TempDir(), io.Discard); e == nil {
			t.Fatal("ambiguous/incomplete pack accepted")
		}
	}
}
func TestZIPCatalog(t *testing.T) {
	reg := os.Getenv("REG_TEST")
	if reg == "" {
		t.Skip("REG_TEST missing")
	}
	b, e := os.ReadFile(reg)
	if e != nil {
		t.Fatal(e)
	}
	items, e := regulation(reg)
	if e != nil {
		t.Fatal(e)
	}
	var id int32
	for _, v := range items {
		if v.Category == "Weapon" && v.ID == 2000000 {
			id = v.ID
		}
	}
	if id == 0 {
		t.Fatal("fixture weapon unavailable")
	}
	fmg := fakeFMG()
	le.PutUint32(fmg[44:], uint32(id))
	le.PutUint32(fmg[48:], uint32(id+1))
	pack := fixtureZIP(t, map[string][]byte{"mod/regulation.bin": b, "mod/msg/engus/item.msgbnd": fakeBinder("WeaponName.fmg", fmg)})
	out := filepath.Join(t.TempDir(), "Editor.html")
	var log bytes.Buffer
	if e = buildZIP(pack, "", "", out, &log); e != nil {
		t.Fatal(e, log.String())
	}
	data, e := os.ReadFile(out)
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range []string{`"status":"zip-game-files"`, `"sourceName":"Overhaul.zip"`, `"id":2000000,"name":"Sword"`, `"rows":[`, `"icons":{}`} {
		if !bytes.Contains(data, []byte(x)) {
			t.Fatal("missing", x)
		}
	}
	if !strings.Contains(log.String(), "Missing message binder:") {
		t.Fatal("missing diagnostics")
	}
	if e = buildZIP(pack, "", "", out, io.Discard); e == nil {
		t.Fatal("overwrite accepted")
	}
}
