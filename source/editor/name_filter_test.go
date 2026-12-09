package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestPlaceholderNames(t *testing.T) {
	for _, s := range []string{"[ERROR]", "[ERROR]Heavy Treespear", " ERROR ", "error: missing", "dummy", "[unused]Test", "", "???"} {
		if usableItemName(s) {
			t.Fatal("accepted", s)
		}
	}
	for _, s := range []string{"Golden Halberd", "Heavy Longsword", "Unseen Blade", "Errorless Sword"} {
		if !usableItemName(s) {
			t.Fatal("rejected", s)
		}
	}
	n := Names{"Weapon": {100: {Text: "Longsword"}, 200: {Text: "[ERROR]"}, 300: {Text: "[ERROR]Heavy Longsword"}}, "Spell": {400: {Text: "[ERROR]"}}, "Goods": {400: {Text: "Glintstone Pebble"}}}
	mergeNames(n, Names{"Weapon": {100: {Text: "[ERROR]"}, 200: {Text: "Longbow"}}})
	a := []Item{{Category: "Weapon", ID: 100}, {Category: "Weapon", ID: 200}, {Category: "Weapon", ID: 300, WeaponMetadata: true, AffinityFamily: true, WeaponOrigin: 100}, {Category: "Spell", ID: 400, SpellGoods: true}}
	if applyNames(a, n) != 3 || a[0].Name != "Longsword" || a[1].Name != "Longbow" || !a[2].NameRejected || a[2].Name != "" || a[3].Name != "Glintstone Pebble" {
		t.Fatal(a)
	}
	r := exportRows(a)
	if !r[2].InternalName || r[2].Name != "" || r[2].ID != 300 {
		t.Fatal(r[2])
	}
}
func TestRealPlaceholderFMGs(t *testing.T) {
	path := os.Getenv("FMG_SAMPLE_ZIP")
	if path == "" {
		t.Skip("sample archive absent")
	}
	z, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	n := Names{}
	count := 0
	for _, f := range z.File {
		cat, pri := nameTable(filepath.Base(f.Name))
		if cat == "" {
			continue
		}
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		m, e := fmg(b)
		if e != nil {
			t.Fatal(e)
		}
		nn := Names{cat: {}}
		for id, s := range m {
			nn[cat][id] = nameVal{Text: s, Priority: pri}
			if !usableItemName(s) {
				count++
			}
		}
		mergeNames(n, nn)
	}
	if count < 100 {
		t.Fatal("expected actual placeholder strings", count)
	}
	var a []Item
	for cat, m := range n {
		for id := range m {
			a = append(a, Item{Category: cat, ID: id})
		}
	}
	applyNames(a, n)
	rejected := 0
	for _, x := range a {
		if x.NameRejected {
			rejected++
		}
		if x.Name != "" && !usableItemName(x.Name) {
			t.Fatal(x)
		}
	}
	t.Logf("%d explicit placeholders in source tables; %d rejected after merge", count, rejected)
}
