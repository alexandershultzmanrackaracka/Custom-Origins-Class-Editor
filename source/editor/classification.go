package main

import (
	"fmt"
	"strings"
)

// ER parameter layouts verified against the supplied regulation and Paramdex.
// Keep the raw Category and ID intact for serialization and CSV export.
var weaponTypes = map[uint16]string{
	1: "Dagger", 3: "Straight sword", 5: "Greatsword", 7: "Colossal sword", 9: "Curved sword", 11: "Curved greatsword", 13: "Katana", 14: "Twinblade", 15: "Thrusting sword", 16: "Heavy thrusting sword", 17: "Axe", 19: "Greataxe", 21: "Hammer", 23: "Great hammer", 24: "Flail", 25: "Spear", 28: "Great spear", 29: "Halberd", 31: "Reaper", 35: "Fist", 37: "Claw", 39: "Whip", 41: "Colossal weapon", 50: "Light bow", 51: "Bow", 53: "Greatbow", 55: "Crossbow", 56: "Ballista", 57: "Glintstone staff", 61: "Sacred seal", 65: "Small shield", 67: "Medium shield", 69: "Greatshield", 81: "Arrow", 83: "Greatarrow", 85: "Bolt", 86: "Greatbolt", 87: "Torch", 88: "Hand-to-hand arts", 89: "Perfume bottle", 90: "Thrusting shield", 91: "Throwing blade", 92: "Backhand blade", 93: "Light greatsword", 94: "Great katana", 95: "Beast claw",
}
var goodsTypes = map[byte]string{0: "Consumables / tools", 1: "Key items", 2: "Crafting materials", 3: "Remembrances", 5: "Sorceries", 7: "Spirit ashes", 8: "Spirit ashes", 9: "Physick flasks", 10: "Crystal tears", 11: "Regenerative materials", 12: "Information items", 14: "Upgrade materials", 15: "Great runes", 16: "Incantations", 17: "Sorceries", 18: "Incantations"}
var armorSlots = []string{"Head", "Chest", "Arms", "Legs"}

func classifyRow(v *Item, p []byte) {
	switch v.Category {
	case "Weapon":
		v.Group = "Weapons"
		if len(p) != 664 {
			return
		}
		v.Classified = true
		t := le.Uint16(p[0x1a6:])
		c := p[0xe6]
		v.Subtype = weaponTypes[t]
		switch c {
		case 13:
			v.Group = "Ammunition"
			v.Ammo = "Arrow"
		case 14:
			v.Group = "Ammunition"
			v.Ammo = "Bolt"
		default:
			switch t {
			case 65, 67, 69, 90:
				v.Group = "Shields"
			case 57, 61:
				v.Group = "Casting tools"
			case 50, 51, 53, 55, 56:
				v.Group = "Ranged weapons"
			default:
				v.Group = "Weapons"
			}
		}
		if v.Subtype == "" {
			v.Subtype = fmt.Sprintf("Weapon type %d", t)
		}
	case "Armor":
		v.Group = "Armor"
		if len(p) != 416 {
			return
		}
		v.Classified = true
		v.Group = "Armor"
		c := int(p[0xd6])
		if c < len(armorSlots) {
			v.Subtype = armorSlots[c]
		} else {
			v.Subtype = fmt.Sprintf("Armor type %d", c)
		}
	case "Goods":
		v.Group = "Other goods"
		if len(p) != 176 {
			return
		}
		v.Classified = true
		t := p[0x3e]
		v.SpellGoods = isSpellGoodsType(t)
		v.Group = goodsTypes[t]
		v.Subtype = v.Group
		if v.Group == "" {
			v.Group = "Other goods"
			v.Subtype = fmt.Sprintf("Goods type %d", t)
		}
		v.QuickEquip = p[0x48]&0x40 != 0 && !v.SpellGoods && v.ID != 10030
	case "Spell":
		v.Group = "Magic"
		v.Subtype = "Spell"
	case "Talisman":
		v.Group = "Talismans"
		v.Subtype = "Talisman"
	}
}

func displayGroup(v Item) string {
	if v.Group != "" {
		return v.Group
	}
	return v.Category
}
func labelItem(v Item) string {
	if v.Subtype != "" {
		return v.Subtype
	}
	return displayGroup(v)
}
func matchQuery(v Item, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	return q == "" || strings.Contains(strings.ToLower(v.Name), q) || strings.Contains(fmt.Sprint(v.ID), q) || strings.Contains(strings.ToLower(labelItem(v)), q) || strings.Contains(strings.ToLower(displayGroup(v)), q)
}

// The ordinary database suppresses the redundant inventory representation only
// when a corresponding Magic row is available and named. Raw CSV keeps both.
func browseItems(items []Item, q, cat string, named bool) []Item {
	spells := map[int32]bool{}
	for _, v := range items {
		if v.Category == "Spell" && (!named || v.Name != "") {
			spells[v.ID] = true
		}
	}
	out := []Item{}
	for _, v := range items {
		if named && v.Name == "" {
			continue
		}
		if cat == "Raw goods" {
			if v.Category != "Goods" {
				continue
			}
		} else {
			if v.Category == "Goods" && v.SpellGoods && spells[v.ID] {
				continue
			}
			if cat != "All" && !(cat == "Magic" && (v.Category == "Spell" || v.SpellGoods)) && cat != displayGroup(v) && cat != v.Subtype {
				continue
			}
		}
		if matchQuery(v, q) {
			out = append(out, v)
		}
	}
	return out
}
func inventoryKey(k string) bool {
	return fieldGroup(k) == 7 && !strings.HasSuffix(k, "Quantity") && !strings.HasSuffix(k, "Type")
}
func compatibleSlot(o origin, k string, v Item) bool {
	if inventoryKey(k) {
		return v.Category == "Goods" || v.Category == "Weapon" || v.Category == "Armor" || v.Category == "Talisman"
	}
	if itemCategory(o, k) != v.Category {
		return false
	}
	if !v.Classified {
		return true
	} // unchanged for unclassified/fixture data
	switch fieldGroup(k) {
	case 1:
		if v.Category == "Weapon" {
			return v.Ammo == ""
		}
		return v.Subtype == k
	case 3:
		if strings.HasPrefix(k, "Arrow") {
			return v.Ammo == "Arrow"
		}
		return v.Ammo == "Bolt"
	case 5, 6:
		return v.QuickEquip
	}
	return true
}
func slotItems(db []Item, o origin, k, q, filter string, named bool) []Item {
	out := []Item{}
	if itemCategory(o, k) == "" {
		return out
	}
	for _, v := range db {
		if !compatibleSlot(o, k, v) || named && v.Name == "" || !matchQuery(v, q) {
			continue
		}
		if filter != "All compatible" && filter != displayGroup(v) && filter != v.Subtype {
			continue
		}
		out = append(out, v)
	}
	return out
}
func assignItem(o *origin, k string, v Item) error {
	if !compatibleSlot(*o, k, v) {
		return fmt.Errorf("%s is not valid for %s", labelItem(v), k)
	}
	if inventoryKey(k) {
		types := map[string]string{"Goods": "0", "Weapon": "1", "Armor": "2", "Talisman": "3"}
		t, ok := types[v.Category]
		if !ok {
			return fmt.Errorf("Unsupported inventory category")
		}
		if e := editValue(o, k+"Type", t); e != nil {
			return e
		}
		if t != "0" {
			o.Values[k+"Quantity"] = "1"
		}
	}
	return editValue(o, k, fmt.Sprint(v.ID))
}
