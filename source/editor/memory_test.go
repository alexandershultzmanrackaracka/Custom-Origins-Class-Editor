package main

import (
	"os"
	"strings"
	"testing"
)

func TestMemoryCountsMultiSlotAndMoon(t *testing.T) {
	o := newOrigin(12)
	db := []Item{{Category: "Spell", ID: 4000, MemoryCost: 1}, {Category: "Spell", ID: 6100, MemoryCost: 2}}
	o.Values["Spell1"] = "4000"
	o.Values["Spell2"] = "6100"
	r := checkMemory(o, db)
	if r.Used != 3 || r.Capacity != 2 || !strings.Contains(r.summary(), "OVER CAPACITY") {
		t.Fatal(r)
	}
	o.Values["Talisman1"] = "1140"
	r = checkMemory(o, db)
	if r.Capacity != 4 || !strings.Contains(r.summary(), "fits") {
		t.Fatal(r)
	}
	o.Values["Talisman1"] = "-1"
	o.Values["MemorySlots"] = "3"
	r = checkMemory(o, db)
	if r.Capacity != 3 || !strings.Contains(r.summary(), "fits") {
		t.Fatal(r)
	}
	o.Values["Inventory1"] = "10030"
	o.Values["Inventory1Quantity"] = "1"
	r = checkMemory(o, db)
	if r.Capacity != 3 || !r.CapacityKnown {
		t.Fatal(r)
	}
	o.Values["Inventory1Quantity"] = "2"
	if checkMemory(o, db).CapacityKnown {
		t.Fatal("contradictory grants accepted")
	}
	delete(o.Values, "MemorySlots")
	r = checkMemory(o, db)
	if r.Capacity != 4 || !r.CapacityKnown {
		t.Fatal(r)
	}
	delete(o.Values, "Spell3")
	if r = checkMemory(o, db); r.Unknown != 1 || strings.Contains(r.summary(), "fits") {
		t.Fatal(r)
	}
}
func TestMemoryActualActiveRegulation(t *testing.T) {
	p := os.Getenv("REG_TEST")
	if p == "" {
		t.Skip("REG_TEST unset")
	}
	a, e := regulation(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, o := range parseDefaults() {
		r := checkMemory(o, a)
		t.Logf("%s: %s %v", o.Values["Name"], r.summary(), r.Lines)
		if !r.CapacityKnown || r.Unknown != 0 {
			t.Fatal(r)
		}
	}
}

// Deliberately non-vanilla data verifies that the same parsed metadata
// feeds both the equipment and memory reports, without a reference overlay.
func TestActiveModdedValues(t *testing.T) {
	o := newOrigin(12)
	o.Values["RightHand1"] = "1000000"
	o.Values["Spell1"] = "4000"
	o.Values["MemorySlots"] = "3"
	w := Item{Category: "Weapon", ID: 1000000}
	wp := make([]byte, 664)
	le.PutUint32(wp[0x10:], 0x41c80000) // 25 weight
	wp[0xf2] = 55
	equipmentFields(&w, wp)
	m := Item{Category: "Spell", ID: 4000}
	mp := make([]byte, 168)
	mp[0x21] = 4
	mp[0x22] = 60
	equipmentFields(&m, mp)
	w.LoadCurve = &equipCurve{X: [5]float64{1, 8, 25, 60, 99}, Y: [5]float64{90, 100, 150, 210, 250}, E: [5]float64{1, 1, 1, 1, 1}}
	db := []Item{w, m}
	r := checkBuild(o, db)
	if r.Weight != 25 || !r.CapacityKnown || r.Capacity < 90 || r.Unmet != 2 {
		t.Fatal(r)
	}
	mr := checkMemory(o, db)
	if mr.Used != 4 || mr.Capacity != 3 || !strings.Contains(mr.summary(), "OVER CAPACITY") {
		t.Fatal(mr)
	}
	// A reload with different modded values must replace the prior calculation.
	le.PutUint32(wp[0x10:], 0x40000000) // 2 weight
	wp[0xf2] = 1
	equipmentFields(&w, wp)
	mp[0x21] = 1
	mp[0x22] = 1
	equipmentFields(&m, mp)
	w.LoadCurve = &equipCurve{X: [5]float64{1, 8, 25, 60, 99}, Y: [5]float64{20, 25, 35, 50, 65}, E: [5]float64{1, 1, 1, 1, 1}}
	db = []Item{w, m}
	r = checkBuild(o, db)
	if r.Weight != 2 || !r.CapacityKnown || r.Capacity >= 90 || r.Unmet != 0 {
		t.Fatal(r)
	}
	mr = checkMemory(o, db)
	if mr.Used != 1 || !strings.Contains(mr.summary(), "fits") {
		t.Fatal(mr)
	}
}
