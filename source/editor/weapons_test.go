package main

import (
	"os"
	"testing"
)

func TestWeaponOptionsActual(t *testing.T) {
	p := os.Getenv("REG_TEST")
	if p == "" {
		t.Skip("REG_TEST not set")
	}
	db, e := regulation(p)
	if e != nil {
		t.Fatal(e)
	}
	w := func(id int32) Item {
		v, _, ok := encodedWeapon(db, id, false)
		if !ok {
			t.Fatalf("missing %d", id)
		}
		return v
	}
	dagger := w(1000000)
	keen := w(1000200)
	gold := w(18080000)
	staff := w(33000000)
	for _, x := range []struct {
		v          Item
		count, max int
	}{{dagger, 13, 25}, {keen, 13, 25}, {gold, 1, 10}, {staff, 1, 25}} {
		a := variantOptions(db, x.v)
		l := upgradeOptions(x.v, false)
		if len(a) != x.count || l[len(l)-1] != x.max {
			t.Fatalf("%d: affinities %d max +%d", x.v.ID, len(a), l[len(l)-1])
		}
	}
	if affinityLabel(keen) != "Keen" {
		t.Fatal(affinityLabel(keen))
	}
	v, e := weaponChoice(db, dagger, keen, 25, false)
	if e != nil || v.ID != 1000225 {
		t.Fatal(v, e)
	}
	v, e = weaponChoice(db, gold, gold, 10, false)
	if e != nil || v.ID != 18080010 {
		t.Fatal(v, e)
	}
	if _, e = weaponChoice(db, gold, gold, 11, false); e == nil {
		t.Fatal("accepted +11 somber")
	}
	if _, e = weaponChoice(db, gold, keen, 0, false); e == nil {
		t.Fatal("accepted unrelated affinity")
	}
	if _, e = weaponChoice(db, dagger, keen, 1, true); e == nil {
		t.Fatal("accepted inventory reinforcement")
	}
	o := newOrigin(12)
	if e = assignItem(&o, "RightHand1", v); e != nil {
		t.Fatal(e)
	}
	if e = validate(o, db); e != nil {
		t.Fatal(e)
	}
	o.Values["RightHand1"] = "18080011"
	if validate(o, db) == nil {
		t.Fatal("raw invalid upgrade allowed")
	}
	o.Values["RightHand1"] = "18080010"
	o.Values["Inventory1Type"] = "1"
	o.Values["Inventory1"] = "18080010"
	o.Values["Inventory1Quantity"] = "1"
	if validate(o, db) == nil {
		t.Fatal("raw inventory reinforcement allowed")
	}
	o.Values["Inventory1"] = "1000200"
	if e = validate(o, db); e != nil {
		t.Fatal(e)
	}
	count := 0
	families := map[int32]bool{}
	for _, v := range db {
		if v.WeaponMetadata {
			count++
		}
		if v.AffinityFamily {
			families[v.WeaponOrigin] = true
		}
	}
	t.Logf("%d weapon rows with upgrade metadata, %d affinity families; Dagger +25, Golden Halberd +10, fixed-affinity staff +25 verified", count, len(families))
}
func TestWeaponOptionConservative(t *testing.T) {
	p := make([]byte, 664)
	le.PutUint32(p[0x60:], 1000000)
	for l := 1; l <= 25; l++ {
		off := 0x60 + 4*l
		if l >= 16 {
			off = 0x250 + 4*(l-16)
		}
		le.PutUint32(p[off:], 1000000)
	}
	p[0x241] = 2
	a := Item{Category: "Weapon", ID: 1000000, Name: "Dagger", Subtype: "Dagger"}
	weaponFields(&a, p)
	b := a
	b.ID = 1000100
	b.Name = "Heavy Dagger"
	db := []Item{a, b}
	attachWeaponData(db, map[int32]bool{0: true, 1: true, 3: true})
	if got := upgradeOptions(db[0], false); len(got) != 2 {
		t.Fatal(got)
	}
	if got := collapseWeaponFamilies(db, "Dagger", true); len(got) != 1 {
		t.Fatal(got)
	}
	if got := collapseWeaponFamilies(db, "1000100", true); len(got) != 2 {
		t.Fatal(got)
	}
	if _, e := weaponChoice(db, db[0], db[1], 2, false); e == nil {
		t.Fatal("missing reinforcement accepted")
	}
	if _, _, ok := encodedWeapon(db, 1000002, true); ok {
		t.Fatal("missing reinforcement accepted")
	}
}
