package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestEquipmentActual(t *testing.T) {
	p := os.Getenv("REG_TEST")
	if p == "" {
		t.Skip("REG_TEST not set")
	}
	db, e := regulation(p)
	if e != nil {
		t.Fatal(e)
	}
	if db[0].LoadCurve == nil {
		t.Fatal("missing curve")
	}
	for _, v := range []struct {
		end  int
		want float64
	}{{1, 45}, {8, 45}, {25, 72}, {60, 120}, {99, 160}} {
		a, ok := db[0].LoadCurve.capacity(v.end)
		if !ok || a != v.want {
			t.Fatalf("END %d: %v", v.end, a)
		}
	}
	counts := map[string]int{}
	for _, v := range db {
		if v.WeightKnown {
			counts[v.Category]++
		}
		if v.RequirementsKnown {
			counts[v.Category+" req"]++
		}
		switch {
		case v.Category == "Weapon" && v.ID == 18080000:
			if v.Weight != 13.5 || v.Requirements != [5]uint8{30, 14, 0, 12, 0} {
				t.Fatal(v)
			}
		case v.Category == "Weapon" && v.ID == 9040000:
			if v.Requirements != [5]uint8{12, 18, 0, 0, 20} {
				t.Fatal(v)
			}
		case v.Category == "Spell" && v.ID == 4000:
			if v.Requirements != [5]uint8{0, 0, 10, 0, 0} {
				t.Fatal(v)
			}
		}
	}
	t.Logf("metadata counts %v", counts)
	for _, o := range parseDefaults() {
		r := checkBuild(o, db)
		t.Logf("%s: %s; %v", o.Values["Name"], r.summary(), r.Lines)
		if r.Weight <= 0 || !r.CapacityKnown {
			t.Fatal(r)
		}
	}
}
func TestBuildWeightAndWarnings(t *testing.T) {
	o := newOrigin(12)
	o.Values["RightHand1"] = "1000005"
	o.Values["LeftHand3"] = "1000000"
	o.Values["Talisman1"] = "1000"
	o.Values["Spell1"] = "4000"
	o.Values["Inventory1"] = "1000000"
	o.Values["Inventory1Type"] = "1"
	o.Values["Arrow1"] = "1000000"
	c := &equipCurve{X: [5]float64{1, 8, 25, 60, 99}, Y: [5]float64{45, 45, 72, 120, 160}, E: [5]float64{1, 1, 1, 1, 1}}
	db := []Item{{Category: "Weapon", ID: 1000000, Weight: 2, WeightKnown: true, RequirementsKnown: true, Requirements: [5]uint8{15, 10, 0, 0, 0}, WeaponMetadata: true, UpgradeMask: 1 << 5, LoadCurve: c}, {Category: "Talisman", ID: 1000, Weight: 1.5, WeightKnown: true}, {Category: "Spell", ID: 4000, RequirementsKnown: true, Requirements: [5]uint8{0, 0, 12, 0, 0}}}
	r := checkBuild(o, db)
	if r.Weight != 5.5 || r.Unmet != 3 || r.UnknownWeight != 0 || r.UnknownReq != 0 {
		t.Fatal(r)
	}
	if !strings.Contains(strings.Join(r.Lines, " "), "two-handed") {
		t.Fatal(r.Lines)
	}
	delete(o.Values, "Head")
	r = checkBuild(o, db)
	if r.UnknownWeight != 1 || strings.Contains(r.summary(), "%,") {
		t.Fatal(r.summary())
	}
	if _, ok := ((*equipCurve)(nil)).capacity(10); ok {
		t.Fatal("nil curve accepted")
	}
	for _, v := range []struct {
		x    float64
		tier string
	}{{.2999, "Light"}, {.3, "Medium"}, {.7, "Heavy"}, {1, "Overloaded"}} {
		if loadTier(v.x) != v.tier {
			t.Fatal(v)
		}
	}
	c.E[1] = -2
	a, _ := c.capacity(16)
	want := 45 + (72-45)*(1-math.Pow(1-8./17, 2))
	if math.Abs(a-want) > 1e-8 {
		t.Fatal(a, want)
	}
}
