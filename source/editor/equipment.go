package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ER Paramdex v6 weapon/protector/magic and v2 accessory layouts.
// Requirements are STR, DEX, INT, FAI, ARC. No passive effects simulated.
var requirementStats = [5]string{"Strength", "Dexterity", "Intelligence", "Faith", "Arcane"}
var requirementShort = [5]string{"STR", "DEX", "INT", "FAI", "ARC"}

func f32(p []byte) float64  { return float64(math.Float32frombits(le.Uint32(p))) }
func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func equipmentFields(v *Item, p []byte) {
	off := -1
	switch v.Category {
	case "Weapon":
		if len(p) == 664 && v.Ammo == "" {
			off = 0x10
			v.Requirements = [5]uint8{p[0xf2], p[0xf3], p[0xf4], p[0xf5], p[0x195]}
			v.RequirementsKnown = true
		}
	case "Armor":
		if len(p) == 416 {
			off = 0x24
		}
	case "Talisman":
		if len(p) == 96 {
			off = 0x0c
		}
	case "Spell":
		if len(p) == 168 {
			v.Requirements = [5]uint8{0, 0, p[0x22], p[0x23], p[0x0e]}
			v.RequirementsKnown = true
			v.MemoryCost = p[0x21]
		}
	}
	if off >= 0 {
		w := f32(p[off:])
		if finite(w) && w >= 0 && w <= 100000 {
			v.Weight = w
			v.WeightKnown = true
		}
	}
}

type equipCurve struct{ X, Y, E [5]float64 }

// CalcCorrectGraph ID 220: equip load as a function of Endurance.
func readEquipCurve(p []byte) *equipCurve {
	if len(p) < 64 || p[44] != 0 || p[45]&4 == 0 {
		return nil
	}
	n := int(le.Uint16(p[10:12]))
	if n < 2 || 64+24*n > len(p) {
		return nil
	}
	first, second := le.Uint64(p[72:80]), le.Uint64(p[96:104])
	if second <= first || second-first != 80 {
		return nil
	}
	for i := 0; i < n; i++ {
		h := p[64+i*24 : 64+(i+1)*24]
		if int32(le.Uint32(h)) != 220 {
			continue
		}
		off := le.Uint64(h[8:])
		if off != first+uint64(i)*80 {
			return nil
		}
		r, e := span(p, off, 80)
		if e != nil {
			return nil
		}
		c := &equipCurve{}
		for j := 0; j < 5; j++ {
			c.X[j] = f32(r[j*4:])
			c.Y[j] = f32(r[20+j*4:])
			c.E[j] = f32(r[40+j*4:])
			if !finite(c.X[j]) || !finite(c.Y[j]) || !finite(c.E[j]) || c.Y[j] <= 0 || (j > 0 && c.X[j] <= c.X[j-1]) {
				return nil
			}
		}
		return c
	}
	return nil
}
func (c *equipCurve) capacity(end int) (float64, bool) {
	if c == nil || end < 1 || end > 99 {
		return 0, false
	}
	x := float64(end)
	if x <= c.X[0] {
		return c.Y[0], true
	}
	if x >= c.X[4] {
		return c.Y[4], true
	}
	for j := 0; j < 4; j++ {
		if x <= c.X[j+1] {
			t := (x - c.X[j]) / (c.X[j+1] - c.X[j])
			e := c.E[j]
			if e > 0 {
				t = math.Pow(t, e)
			} else if e < 0 {
				t = 1 - math.Pow(1-t, -e)
			} else {
				return 0, false
			}
			y := c.Y[j] + (c.Y[j+1]-c.Y[j])*t
			return y, finite(y) && y > 0
		}
	}
	return 0, false
}
func loadTier(r float64) string {
	switch {
	case r < .3:
		return "Light"
	case r < .7:
		return "Medium"
	case r < 1:
		return "Heavy"
	default:
		return "Overloaded"
	}
}
func requirementText(o origin, v Item) (string, bool) {
	if !v.RequirementsKnown {
		return "Requirements unavailable", false
	}
	var all, missing []string
	twoHand := false
	for i, n := range v.Requirements {
		if n == 0 {
			continue
		}
		all = append(all, fmt.Sprintf("%s %d", requirementShort[i], n))
		a, e := number(o.Values[requirementStats[i]], 1, 99)
		if e != nil {
			missing = append(missing, requirementShort[i]+" unknown")
			continue
		}
		if a < int(n) {
			missing = append(missing, fmt.Sprintf("%s +%d", requirementShort[i], int(n)-a))
			if i == 0 && v.Category == "Weapon" && a*3/2 >= int(n) {
				twoHand = true
			}
		}
	}
	if len(all) == 0 {
		return "No attribute requirements", true
	}
	s := strings.Join(all, " / ")
	if len(missing) > 0 {
		s += " | Missing: " + strings.Join(missing, ", ")
		if twoHand {
			s += " (STR may be met two-handed)"
		}
		return s, false
	}
	return s + " | Met (base stats)", true
}
func equipmentItem(o origin, key string, db []Item) (Item, bool) {
	id, e := strconv.ParseInt(o.Values[key], 10, 32)
	if e != nil || id < 0 {
		return Item{}, false
	}
	cat := itemCategory(o, key)
	if cat == "Weapon" {
		v, _, ok := encodedWeapon(db, int32(id), equippedWeaponKey(key))
		return v, ok
	}
	for _, v := range db {
		if v.Category == cat && v.ID == int32(id) {
			return v, true
		}
	}
	return Item{}, false
}

var weightSlots = []string{"RightHand1", "RightHand2", "RightHand3", "LeftHand1", "LeftHand2", "LeftHand3", "Head", "Chest", "Arms", "Legs", "Talisman1", "Talisman2", "Talisman3", "Talisman4"}

type buildCheck struct {
	Weight, Capacity                 float64
	CapacityKnown                    bool
	UnknownWeight, UnknownReq, Unmet int
	Lines                            []string
}

func checkBuild(o origin, db []Item) buildCheck {
	var r buildCheck
	if len(db) == 0 {
		return r
	}
	end, e := number(o.Values["Endurance"], 1, 99)
	if e == nil {
		r.Capacity, r.CapacityKnown = db[0].LoadCurve.capacity(end)
	}
	for _, k := range weightSlots {
		raw, ok := o.Values[k]
		if !ok || raw == "" {
			r.UnknownWeight++
			if equippedWeaponKey(k) {
				r.UnknownReq++
				r.Lines = append(r.Lines, k+": inherited (weight and requirements unknown)")
			} else {
				r.Lines = append(r.Lines, k+": inherited (weight unknown)")
			}
			continue
		}
		if raw == "-1" {
			continue
		}
		v, ok := equipmentItem(o, k, db)
		if !ok || !v.WeightKnown {
			r.UnknownWeight++
			r.Lines = append(r.Lines, k+": weight unavailable")
		} else {
			r.Weight += v.Weight
		}
		if equippedWeaponKey(k) {
			r.addReq(o, k, v, ok)
		}
	}
	for j := 1; j <= 7; j++ {
		k := fmt.Sprintf("Spell%d", j)
		raw, ok := o.Values[k]
		if !ok || raw == "" {
			r.UnknownReq++
			r.Lines = append(r.Lines, k+": inherited (requirements unknown)")
			continue
		}
		if raw == "-1" {
			continue
		}
		v, ok := equipmentItem(o, k, db)
		r.addReq(o, k, v, ok)
	}
	return r
}
func (r *buildCheck) addReq(o origin, k string, v Item, ok bool) {
	if !ok || !v.RequirementsKnown {
		r.UnknownReq++
		r.Lines = append(r.Lines, k+": requirements unavailable")
		return
	}
	s, met := requirementText(o, v)
	if !met {
		r.Unmet++
	}
	n := v.Name
	if n == "" {
		n = fmt.Sprint(v.ID)
	}
	r.Lines = append(r.Lines, k+" "+n+": "+s)
}
func (r buildCheck) summary() string {
	w := fmt.Sprintf("Weight %.1f", r.Weight)
	if r.UnknownWeight > 0 {
		w = fmt.Sprintf("Known weight %.1f (%d unresolved slots)", r.Weight, r.UnknownWeight)
	}
	if r.CapacityKnown {
		w += fmt.Sprintf(" / %.1f base capacity", r.Capacity)
		if r.UnknownWeight == 0 {
			w += fmt.Sprintf(" (%.1f%%, %s)", 100*r.Weight/r.Capacity, loadTier(r.Weight/r.Capacity))
		}
	} else {
		w += " / capacity unavailable"
	}
	return w + fmt.Sprintf(" | %d unmet, %d unknown requirements", r.Unmet, r.UnknownReq)
}
func itemEquipmentText(o origin, v Item) string {
	a := []string{}
	if v.WeightKnown {
		a = append(a, fmt.Sprintf("Weight %.1f", v.Weight))
	}
	if v.RequirementsKnown {
		s, _ := requirementText(o, v)
		a = append(a, s)
	}
	return addMemoryText(strings.Join(a, " | "), v)
}
func databaseEquipmentText(v Item) string {
	a := []string{}
	if v.WeightKnown {
		a = append(a, fmt.Sprintf("Weight %.1f", v.Weight))
	}
	if v.RequirementsKnown {
		var r []string
		for i, n := range v.Requirements {
			if n > 0 {
				r = append(r, fmt.Sprintf("%s %d", requirementShort[i], n))
			}
		}
		if len(r) == 0 {
			r = append(r, "None")
		}
		a = append(a, "Requires: "+strings.Join(r, " / "))
	}
	if len(a) == 0 {
		return addMemoryText(v.NameSource, v)
	}
	return addMemoryText(strings.Join(a, " | "), v)
}
