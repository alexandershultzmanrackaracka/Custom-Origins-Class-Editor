package main

import (
	"fmt"
	"sort"
	"strings"
)

// EquipParamWeapon ER layout v6, 664-byte rows. Origin links describe the
// supported level per weapon. ReinforceParamWeapon must also contain the level.
func weaponFields(v *Item, p []byte) {
	if v.Category != "Weapon" || len(p) != 664 || v.Ammo != "" {
		return
	}
	v.WeaponMetadata = true
	v.WeaponOrigin = int32(le.Uint32(p[0x60:]))
	v.Infusable = p[0x241] != 0 && p[0x109]&0x80 == 0
	v.ReinforceType = int32(int16(le.Uint16(p[0xda:])))
	for l := 0; l <= 25; l++ {
		off := 0x60 + 4*l
		if l >= 16 {
			off = 0x250 + 4*(l-16)
		}
		if int32(le.Uint32(p[off:])) >= 0 {
			v.UpgradeMask |= 1 << l
		}
	}
}
func attachWeaponData(db []Item, reinforcement map[int32]bool) {
	w := map[int32]Item{}
	for _, v := range db {
		if v.Category == "Weapon" {
			w[v.ID] = v
		}
	}
	for i := range db {
		v := &db[i]
		if !v.WeaponMetadata {
			continue
		}
		// An exact raw row always supports +0. Do not invent higher levels.
		mask := uint32(1)
		for l := 1; l <= 25; l++ {
			if v.ID%100 != 0 || v.ReinforceType < 0 || v.UpgradeMask&(1<<l) == 0 || !reinforcement[v.ReinforceType+int32(l)] || !reinforcement[v.ReinforceType] {
				break
			}
			mask |= 1 << l
		}
		v.UpgradeMask = mask
		b, ok := w[v.WeaponOrigin]
		delta := v.ID - v.WeaponOrigin
		if ok && b.WeaponMetadata && b.WeaponOrigin == b.ID && b.Infusable && v.Infusable && b.Subtype == v.Subtype && delta >= 0 && delta <= 1200 && delta%100 == 0 {
			v.AffinityFamily = true
		}
	}
}

var affinityLabels = []string{"Standard", "Heavy", "Keen", "Quality", "Fire", "Flame Art", "Lightning", "Sacred", "Magic", "Cold", "Poison", "Blood", "Occult"}

func affinityLabel(v Item) string {
	if v.AffinityFamily {
		return affinityLabels[(v.ID-v.WeaponOrigin)/100]
	}
	if v.Infusable {
		return "Original / fixed row"
	}
	return "Fixed affinity"
}
func variantOptions(db []Item, v Item) []Item {
	if !v.AffinityFamily {
		return []Item{v}
	}
	out := []Item{}
	for _, x := range db {
		if x.Category == "Weapon" && x.AffinityFamily && x.WeaponOrigin == v.WeaponOrigin {
			out = append(out, x)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func upgradeOptions(v Item, inventory bool) []int {
	out := []int{0}
	if inventory || !v.WeaponMetadata {
		return out
	}
	for l := 1; l <= 25; l++ {
		if v.UpgradeMask&(1<<l) != 0 {
			out = append(out, l)
		}
	}
	return out
}
func equippedWeaponKey(k string) bool {
	return strings.HasPrefix(k, "RightHand") || strings.HasPrefix(k, "LeftHand")
}
func encodedWeapon(db []Item, id int32, allowUpgrade bool) (Item, int, bool) {
	// Exact rows take precedence over encoded IDs (important for unusual mod IDs).
	for _, v := range db {
		if v.Category == "Weapon" && v.ID == id {
			return v, 0, true
		}
	}
	if allowUpgrade && id >= 0 {
		l := int(id % 100)
		if l > 0 && l <= 25 {
			for _, v := range db {
				if v.Category == "Weapon" && v.ID == id-int32(l) && v.WeaponMetadata && v.UpgradeMask&(1<<l) != 0 {
					return v, l, true
				}
			}
		}
	}
	return Item{}, 0, false
}
func weaponChoice(db []Item, base, variant Item, level int, inventory bool) (Item, error) {
	ok := false
	for _, v := range variantOptions(db, base) {
		if v.ID == variant.ID {
			variant = v
			ok = true
			break
		}
	}
	if !ok {
		return Item{}, fmt.Errorf("Unavailable affinity for this weapon")
	}
	ok = false
	for _, l := range upgradeOptions(variant, inventory) {
		if l == level {
			ok = true
			break
		}
	}
	if !ok {
		return Item{}, fmt.Errorf("Unsupported reinforcement level +%d", level)
	}
	if level != 0 {
		id := variant.ID + int32(level)
		v, l, ok := encodedWeapon(db, id, true)
		if !ok || v.ID != variant.ID || l != level {
			return Item{}, fmt.Errorf("Reinforcement ID conflicts with another row")
		}
		variant.ID = id
	}
	return variant, nil
}

// Collapse confirmed affinity families only in normal named editor searches.
// Raw ID searches and unnamed mode keep the original rows available.
func collapseWeaponFamilies(matches []Item, q string, named bool) []Item {
	if !named {
		return matches
	}
	if _, e := number(strings.TrimSpace(q), 0, 999999999); e == nil {
		return matches
	}
	bases := map[int32]bool{}
	for _, v := range matches {
		if v.Category == "Weapon" && v.AffinityFamily && v.ID == v.WeaponOrigin && v.Name != "" {
			bases[v.ID] = true
		}
	}
	out := []Item{}
	for _, v := range matches {
		if v.Category == "Weapon" && v.AffinityFamily && v.ID != v.WeaponOrigin && bases[v.WeaponOrigin] {
			continue
		}
		out = append(out, v)
	}
	return out
}
