package main

import (
	"fmt"
	"strconv"
	"strings"
)

type memoryCheck struct {
	Used, Capacity, Unknown, MoonBonus int
	CapacityKnown, MoonUnknown         bool
	Lines                              []string
}

// The DLL grants MemorySlots-2 stones (or uses an explicit matching grant).
// Inventory is not inherited from the native starting-class row.
func checkMemory(o origin, db []Item) memoryCheck {
	r := memoryCheck{Capacity: 2, CapacityKnown: true}
	stones, free, stoneEntries := 0, 0, 0
	for i := 1; i <= 5; i++ {
		k := fmt.Sprintf("Inventory%d", i)
		id, idErr := strconv.Atoi(o.Values[k])
		if o.Values[k] == "" || (idErr == nil && id < 0) {
			free++
			continue
		}
		qty := 1
		if s, ok := o.Values[k+"Quantity"]; ok {
			var e error
			qty, e = number(s, 0, 999)
			if e != nil {
				r.CapacityKnown = false
				continue
			}
		}
		if qty == 0 {
			free++
			continue
		}
		if idErr != nil {
			r.CapacityKnown = false
			continue
		}
		typ, te := typeNum(o.Values[k+"Type"])
		if te != nil {
			r.CapacityKnown = false
			continue
		}
		if typ == 0 && id == 10030 {
			stones = qty
			stoneEntries++
		}
	}
	if stoneEntries > 1 || stones > 8 {
		r.CapacityKnown = false
	}
	r.Capacity += stones
	if s, ok := o.Values["MemorySlots"]; ok && s != "" {
		m, e := number(s, 2, 10)
		if e != nil || (stoneEntries > 0 && stones != m-2) || (stoneEntries == 0 && m > 2 && free == 0) {
			r.CapacityKnown = false
		} else {
			r.Capacity = m
		}
	}
	for i := 1; i <= 4; i++ {
		k := fmt.Sprintf("Talisman%d", i)
		s, ok := o.Values[k]
		if !ok || s == "" {
			r.MoonUnknown = true
			continue
		}
		if s == "1140" {
			r.MoonBonus = 2
		}
	}
	if r.MoonBonus > 0 {
		r.MoonUnknown = false
	}
	r.Capacity += r.MoonBonus
	seen := map[int32]bool{}
	for i := 1; i <= 7; i++ {
		k := fmt.Sprintf("Spell%d", i)
		s, ok := o.Values[k]
		if !ok || s == "" {
			r.Unknown++
			r.Lines = append(r.Lines, k+": inherited (memory cost unknown)")
			continue
		}
		if s == "-1" {
			continue
		}
		v, ok := equipmentItem(o, k, db)
		if !ok || v.MemoryCost == 0 {
			r.Unknown++
			r.Lines = append(r.Lines, k+": active regulation memory cost unavailable")
			continue
		}
		r.Used += int(v.MemoryCost)
		n := v.Name
		if n == "" {
			n = fmt.Sprint(v.ID)
		}
		note := ""
		if seen[v.ID] {
			note = " (duplicate spell; review)"
		}
		seen[v.ID] = true
		r.Lines = append(r.Lines, fmt.Sprintf("%s %s: %d memory slot(s)%s", k, n, v.MemoryCost, note))
	}
	if r.MoonBonus > 0 {
		r.Lines = append(r.Lines, "Moon of Nokstella: +2 memory slots while equipped (standard effect assumed)")
	}
	if r.MoonUnknown {
		r.Lines = append(r.Lines, "Inherited talisman slots may alter memory capacity")
	}
	if !r.CapacityKnown {
		r.Lines = append(r.Lines, "Memory Stone configuration invalid or unresolved; review inventory grants")
	}
	return r
}
func (r memoryCheck) summary() string {
	use := fmt.Sprintf("Memory %d", r.Used)
	if r.Unknown > 0 {
		use = fmt.Sprintf("Memory >=%d (%d unknown spells)", r.Used, r.Unknown)
	}
	if !r.CapacityKnown {
		return use + " / capacity unresolved"
	}
	use += fmt.Sprintf(" / %d", r.Capacity)
	if r.MoonBonus > 0 {
		use += " incl. Moon +2"
	}
	if r.MoonUnknown {
		use += " (known capacity)"
	}
	if r.Used > r.Capacity {
		if r.MoonUnknown && r.Used <= r.Capacity+2 {
			use += " | possible over capacity"
		} else {
			use += " | OVER CAPACITY"
		}
	} else if r.Unknown == 0 && !r.MoonUnknown {
		use += " | fits"
	}
	return use
}
func memoryCostText(v Item) string {
	if v.Category != "Spell" {
		return ""
	}
	if v.MemoryCost == 0 {
		return "Active regulation memory cost unavailable"
	}
	return fmt.Sprintf("Memory: %d slot(s)", v.MemoryCost)
}
func addMemoryText(s string, v Item) string {
	return strings.Trim(strings.Join([]string{s, memoryCostText(v)}, " | "), " |")
}
