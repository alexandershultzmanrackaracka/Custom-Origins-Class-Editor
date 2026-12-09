package main

import (
	"os"
	"testing"
)

func TestClassificationAndSlotFilters(t *testing.T) {
	path := os.Getenv("REG_TEST")
	if path == "" {
		t.Skip("REG_TEST not set")
	}
	db, e := regulation(path)
	if e != nil {
		t.Fatal(e)
	}
	index := map[string]map[int32]Item{}
	counts := map[string]int{}
	for _, v := range db {
		if index[v.Category] == nil {
			index[v.Category] = map[int32]Item{}
		}
		index[v.Category][v.ID] = v
		counts[displayGroup(v)]++
		if (v.Category == "Armor" || v.Category == "Weapon" || v.Category == "Goods") && !v.Classified {
			t.Fatal("unclassified", v)
		}
	}
	for _, x := range []struct {
		cat   string
		id    int32
		label string
	}{{"Weapon", 18080000, "Halberd"}, {"Weapon", 32080000, "Greatshield"}, {"Weapon", 34000000, "Sacred seal"}, {"Weapon", 50000000, "Arrow"}, {"Weapon", 51000000, "Greatarrow"}, {"Weapon", 52000000, "Bolt"}, {"Weapon", 53000000, "Greatbolt"}, {"Armor", 270000, "Head"}, {"Armor", 270100, "Chest"}, {"Armor", 270200, "Arms"}, {"Armor", 270300, "Legs"}, {"Goods", 10030, "Key items"}, {"Goods", 20720, "Crafting materials"}, {"Spell", 4000, "Sorceries"}, {"Spell", 6600, "Incantations"}} {
		v := index[x.cat][x.id]
		if labelItem(v) != x.label {
			t.Fatalf("%s %d: %s vs %s", x.cat, x.id, labelItem(v), x.label)
		}
	}
	o := newOrigin(12)
	for _, x := range []struct {
		k, cat string
		id     int32
		ok     bool
	}{{"Head", "Armor", 270000, true}, {"Head", "Armor", 270100, false}, {"RightHand1", "Weapon", 50000000, false}, {"RightHand1", "Weapon", 32080000, true}, {"Arrow1", "Weapon", 50000000, true}, {"Arrow1", "Weapon", 52000000, false}, {"Bolt1", "Weapon", 53000000, true}, {"Spell1", "Goods", 4000, false}, {"Spell1", "Spell", 4000, true}, {"Item1", "Goods", 4000, false}, {"Pouch1", "Goods", 10030, false}, {"Item1", "Goods", 20720, false}, {"Item1", "Goods", 1700, true}, {"Inventory1", "Goods", 4000, true}, {"Inventory1", "Spell", 4000, false}, {"Inventory1", "Armor", 270000, true}} {
		if compatibleSlot(o, x.k, index[x.cat][x.id]) != x.ok {
			t.Fatalf("wrong filter %+v", x)
		}
	}
	if e := assignItem(&o, "Inventory1", index["Weapon"][18080000]); e != nil || o.Values["Inventory1Type"] != "1" || o.Values["Inventory1Quantity"] != "1" {
		t.Fatal(o, e)
	}
	if e := assignItem(&o, "Inventory1", index["Goods"][4000]); e != nil || o.Values["Inventory1Type"] != "0" || o.Values["Inventory1"] != "4000" {
		t.Fatal(o, e)
	}
	if e := assignItem(&o, "Head", index["Armor"][270100]); e == nil {
		t.Fatal("wrong armor accepted")
	}
	if e := assignItem(&o, "Spell1", index["Spell"][4000]); e != nil || o.Values["Spell1"] != "4000" {
		t.Fatal(o, e)
	}
	if _, e := generate(parseDefaults(), db); e != nil {
		t.Fatal(e)
	}
	t.Logf("actual regulation group counts: %v", counts)
}
func TestSpellDedupAndRawInventory(t *testing.T) {
	db := []Item{{Category: "Goods", ID: 4000, Name: "Carian Greatsword", SpellGoods: true, Group: "Sorceries", Classified: true}, {Category: "Spell", ID: 4000, Name: "Carian Greatsword", Group: "Sorceries", SpellGoods: true}, {Category: "Goods", ID: 4001, Name: "Other spell", SpellGoods: true, Group: "Sorceries"}, {Category: "Weapon", ID: 4000, Name: "Different sword", Group: "Weapons"}}
	if a := browseItems(db, "Carian", "All", true); len(a) != 1 || a[0].Category != "Spell" {
		t.Fatal(a)
	}
	if a := browseItems(db, "Carian", "Raw goods", true); len(a) != 1 || a[0].Category != "Goods" {
		t.Fatal(a)
	}
	if a := browseItems(db, "Other", "Sorceries", true); len(a) != 1 || a[0].Category != "Goods" {
		t.Fatal(a)
	}
	o := newOrigin(12)
	if a := slotItems(db, o, "Inventory1", "Carian", "All compatible", true); len(a) != 1 || a[0].Category != "Goods" {
		t.Fatal(a)
	}
	if a := slotItems(db, o, "Spell1", "Carian", "All compatible", true); len(a) != 1 || a[0].Category != "Spell" {
		t.Fatal(a)
	}
}
func TestUnsupportedMetadataLayout(t *testing.T) {
	v := Item{Category: "Weapon", ID: 1}
	classifyRow(&v, make([]byte, 663))
	if v.Classified {
		t.Fatal("unexpected layout accepted")
	}
}
