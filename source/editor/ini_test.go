package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestINIRealConfigRoundtrip(t *testing.T) {
	p := os.Getenv("ORIGINS_TEST_INI")
	if p == "" {
		t.Skip("set ORIGINS_TEST_INI")
	}
	b, e := readINIFile(p)
	if e != nil {
		t.Fatal(e)
	}
	d, r, e := importINI(b)
	if e != nil {
		t.Fatal(e)
	}
	if !equalRoster(r, parseDefaults()) {
		t.Fatal("live and bundled roster differ")
	}
	s, e := mergedINI(d, r, nil)
	if e != nil {
		t.Fatal(e)
	}
	_, r2, e := importINI(iniBytes(s))
	if e != nil || !equalRoster(r, r2) {
		t.Fatal("roundtrip", e)
	}
}
func TestINIPreserveSettingsAndReorder(t *testing.T) {
	s := strings.Replace(defaultINI, "SeamlessCompatibility=1", "SeamlessCompatibility=1\n; preserve me\nUnrecognizedGlobal=42", 1)
	s = strings.Replace(s, "Name=Carian Spellblade", "name=\"Carian Spellblade\"\nUnknownClassField=\"Keep me\"", 1)
	s += "\n[OtherPlugin]\nSetting=unchanged\n"
	d, r, e := importINI([]byte(s))
	if e != nil {
		t.Fatal(e)
	}
	r[1], r[2] = r[2], r[1]
	r[2].Values["Name"] = "Carian 月 Knight"
	out, e := mergedINI(d, r, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []string{"SeamlessCompatibility=1", "; preserve me", "[OtherPlugin]\r\nSetting=unchanged", "Slot00=9\r\nSlot01=15\r\nSlot02=14", "UnknownClassField=\"Keep me\""} {
		if !strings.Contains(out, v) {
			t.Fatalf("lost %s", v)
		}
	}
	_, rr, e := importINI(iniBytes(out))
	if e != nil || !equalRoster(r, rr) {
		t.Fatal("roundtrip failed", e)
	}
}
func TestINIImportSafety(t *testing.T) {
	for _, s := range []string{strings.Replace(defaultINI, "Slot01=14", "Slot01=9", 1), strings.Replace(defaultINI, "Slot01=14", "Slot01=32", 1), strings.Replace(defaultINI, "Slot02=15", "Slot32=15", 1), defaultINI + "\n[general]\n", strings.Replace(defaultINI, "Slot01=14", "Slot01=14\nslot01=15", 1), strings.Replace(defaultINI, "[Origin02]", "[Wrong]", 1)} {
		if _, _, e := importINI([]byte(s)); e == nil {
			t.Fatal("accepted invalid roster")
		}
	}
	for _, b := range [][]byte{[]byte{255, 254, 0}, []byte{255, 254, 0, 216}, []byte{0xff, 0xfe, 0, 0}, []byte{0xff, 0xfe, 0, 0, 0}} {
		if _, _, e := importINI(b); e == nil {
			t.Fatal("accepted invalid encoding")
		}
	}
	for _, b := range [][]byte{[]byte(defaultINI), append([]byte{0xef, 0xbb, 0xbf}, []byte(defaultINI)...), iniBytes(defaultINI)} {
		_, r, e := importINI(b)
		if e != nil || !equalRoster(r, parseDefaults()) {
			t.Fatal("encoding", e)
		}
	}
}
func TestINISaveBackupAndExternalChange(t *testing.T) {
	p := filepath.Join(t.TempDir(), "CustomOriginsProbe.ini")
	old := []byte(defaultINI)
	if e := os.WriteFile(p, old, 0600); e != nil {
		t.Fatal(e)
	}
	d, r, e := importINI(old)
	if e != nil {
		t.Fatal(e)
	}
	r[0].Values["Name"] = "Golden Sentinel"
	s, e := mergedINI(d, r, nil)
	if e != nil {
		t.Fatal(e)
	}
	newData := iniBytes(s)
	backup, e := saveExistingINI(p, old, newData)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(backup)
	if !bytes.Equal(b, old) {
		t.Fatal("backup differs")
	}
	b, _ = os.ReadFile(p)
	if !bytes.Equal(b, newData) {
		t.Fatal("save differs")
	}
	if _, e = saveExistingINI(p, old, old); e == nil {
		t.Fatal("overwrote externally changed file")
	}
	b, _ = os.ReadFile(p)
	if !bytes.Equal(b, newData) {
		t.Fatal("changed despite conflict")
	}
	if _, e = saveExistingINI(p, newData, old); e != nil {
		t.Fatal("second save", e)
	}
}
func TestDiscoverModINI(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "mods", "Custom Origins")
	os.MkdirAll(p, 0700)
	os.WriteFile(filepath.Join(p, "CustomOriginsProbe.ini"), []byte(defaultINI), 0600)
	os.WriteFile(filepath.Join(p, "CustomOriginsProbe.ini.bak"), []byte(defaultINI), 0600)
	hits, e := discoverModINI(root)
	if e != nil || len(hits) != 1 {
		t.Fatal(hits, e)
	}
	os.WriteFile(filepath.Join(root, "CustomOriginsProbe.ini"), []byte(defaultINI), 0600)
	hits, e = discoverModINI(root)
	if e != nil || len(hits) != 2 {
		t.Fatal(hits, e)
	}
}
func TestCloneDirty(t *testing.T) {
	r := parseDefaults()
	s := cloneRoster(r)
	if !equalRoster(r, s) {
		t.Fatal("initial")
	}
	r[0].Values["Name"] = "Changed"
	if equalRoster(r, s) || s[0].Values["Name"] != "Tree Sentinel" {
		t.Fatal("not independent")
	}
}
func TestAutomaticRosterCount(t *testing.T) {
	s := strings.Replace(defaultINI, "SeamlessCompatibility=1", "SeamlessCompatibility=1\nVisibleOrigins=1\nVerboseDiagnostics=1\nEnableCustomStats=0", 1)
	d, r, e := importINI([]byte(s))
	if e != nil || len(r) != 3 {
		t.Fatal("automatic count", e, len(r))
	}
	out, e := mergedINI(d, r, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"VisibleOrigins=", "VerboseDiagnostics=", "EnableCustomStats="} {
		if strings.Contains(out, k) {
			t.Fatal("obsolete key", k)
		}
	}
	if !strings.Contains(out, "SeamlessCompatibility=1") {
		t.Fatal("compat lost")
	}
	for _, bad := range []string{strings.Replace(defaultINI, "Slot01=14\n", "", 1), strings.Replace(defaultINI, "Slot02=15", "Slot03=15", 1)} {
		if _, _, e := importINI([]byte(bad)); e == nil {
			t.Fatal("accepted gap")
		}
	}
}
