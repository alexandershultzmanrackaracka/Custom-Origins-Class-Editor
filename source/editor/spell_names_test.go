package main

import (
	"os"
	"strings"
	"testing"
)

func TestSpellGoodsNames(t *testing.T) {
	a := []Item{{Category: "Spell", ID: 4000, SpellGoods: true}, {Category: "Spell", ID: 6600, SpellGoods: true}, {Category: "Spell", ID: 8000}, {Category: "Spell", ID: 53010}, {Category: "Goods", ID: 4000}, {Category: "Weapon", ID: 4000}}
	n := Names{"Goods": {4000: {Text: "Glintstone Pebble", Source: "GoodsName.fmg"}, 6600: {Text: "Golden Vow", Source: "GoodsName_dlc02.fmg"}, 8000: {Text: "Not a spell"}, 53010: {Text: "Unrelated item"}}, "Spell": {6600: {Text: "Custom Vow", Source: "MagicName.fmg"}}}
	if applyNames(a, n) != 3 || a[0].Name != "Glintstone Pebble" || a[1].Name != "Custom Vow" || a[2].Name != "" || a[3].Name != "" || a[4].Name != "Glintstone Pebble" || a[5].Name != "" {
		t.Fatal(a)
	}
	if a[0].NameSource != "GoodsName.fmg" || a[1].NameSource != "MagicName.fmg" {
		t.Fatal("wrong provenance")
	}
	if len(search(a, "pebble", "Spell", true)) != 1 || a[0].ID != 4000 {
		t.Fatal("search or ID changed")
	}
	mergeNames(n, Names{"Goods": {4000: {Text: "Renamed Pebble", Source: "GoodsName_dlc02.fmg"}}})
	applyNames(a, n)
	if a[0].Name != "Renamed Pebble" {
		t.Fatal("override not resolved")
	}
	applyNames(a, Names{})
	for _, x := range a {
		if x.Name != "" || x.NameSource != "" {
			t.Fatal("stale name", x)
		}
	}
}
func TestSpellGoodsActualRegulation(t *testing.T) {
	p := os.Getenv("REG_TEST")
	if p == "" {
		t.Skip("REG_TEST not set")
	}
	a, e := regulation(p)
	if e != nil {
		t.Fatal(e)
	}
	count := 0
	want := map[int32]bool{4000: false, 4010: false, 4070: false, 4440: false, 6600: false, 6900: false}
	n := Names{"Goods": {}}
	for _, x := range a {
		if x.Category == "Spell" && x.SpellGoods {
			count++
			n["Goods"][x.ID] = nameVal{Text: "Fixture", Source: "GoodsName.fmg"}
			if _, ok := want[x.ID]; ok {
				want[x.ID] = true
			}
		}
	}
	if count != 213 {
		t.Fatalf("matched %d spell goods, expected 213", count)
	}
	for id, ok := range want {
		if !ok {
			t.Fatal("missing spell", id)
		}
	}
	applyNames(a, n)
	named := 0
	for _, x := range a {
		if x.Category == "Spell" && x.Name != "" {
			named++
			if !x.SpellGoods || !strings.Contains(x.NameSource, "GoodsName") {
				t.Fatal(x)
			}
		}
	}
	if named != 213 {
		t.Fatal(named)
	}
	t.Logf("%d of 317 Magic rows match eligible spell goods IDs; fixture name lookup passed", named)
}
