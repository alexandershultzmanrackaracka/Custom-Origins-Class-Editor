package main

import (
	_ "embed"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
)

//go:embed defaults.ini
var defaultINI string

type fieldDef struct {
	Key      string
	Min, Max int
}
type origin struct {
	ID     int
	Values map[string]string
}

var statKeys = []string{"Vigor", "Mind", "Endurance", "Strength", "Dexterity", "Intelligence", "Faith", "Arcane"}
var groups = []string{"Identity & attributes", "Weapons & armor", "Talismans", "Ammunition", "Magic", "Consumables", "Pouch", "Inventory injection"}

func fieldGroup(k string) int {
	switch {
	case strings.HasPrefix(k, "RightHand"), strings.HasPrefix(k, "LeftHand"), k == "Head", k == "Chest", k == "Arms", k == "Legs":
		return 1
	case strings.HasPrefix(k, "Talisman"):
		return 2
	case strings.HasPrefix(k, "Arrow"), strings.HasPrefix(k, "Bolt"):
		return 3
	case strings.HasPrefix(k, "Spell"), k == "MemorySlots":
		return 4
	case strings.HasPrefix(k, "Item"):
		return 5
	case strings.HasPrefix(k, "Pouch"):
		return 6
	case strings.HasPrefix(k, "Inventory"):
		return 7
	}
	return 0
}
func groupKeys(g int) []string {
	r := []string{}
	if g == 0 {
		r = append(r, "Name", "Description")
	}
	for _, f := range numericFields {
		if fieldGroup(f.Key) == g {
			r = append(r, f.Key)
		}
	}
	return r
}
func parseDefaults() []origin {
	sections := map[string]map[string]string{}
	var sec map[string]string
	for _, line := range strings.Split(defaultINI, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			sec = map[string]string{}
			sections[line[1:len(line)-1]] = sec
		} else if k, v, ok := strings.Cut(line, "="); ok && sec != nil && !strings.HasPrefix(line, ";") {
			sec[k] = v
		}
	}
	n := len(sections["Origins"])
	r := []origin{}
	for i := 0; i < n; i++ {
		id, _ := strconv.Atoi(sections["Origins"][fmt.Sprintf("Slot%02d", i)])
		r = append(r, origin{id, sections[fmt.Sprintf("Origin%02d", i)]})
	}
	return r
}
func newOrigin(id int) origin {
	v := map[string]string{"Name": fmt.Sprintf("New Origin %d", id), "Description": "A new custom Origin."}
	for _, f := range numericFields {
		if f.Min < 0 {
			v[f.Key] = "-1"
		} else {
			v[f.Key] = strconv.Itoa(f.Min)
		}
	}
	for _, k := range statKeys {
		v[k] = "10"
	}
	v["Level"] = "1"
	return origin{id, v}
}
func number(s string, min, max int) (int, error) {
	n, e := strconv.Atoi(s)
	if e != nil || n < min || n > max || strings.HasPrefix(s, "+") {
		return 0, fmt.Errorf("Expected an integer from %d to %d", min, max)
	}
	return n, nil
}
func level(o origin) (int, error) {
	sum := 0
	for _, k := range statKeys {
		n, e := number(o.Values[k], 1, 99)
		if e != nil {
			return 0, fmt.Errorf("%s: %w", k, e)
		}
		sum += n
	}
	return sum - 79, nil
}
func typeNum(s string) (int, error) {
	switch strings.ToLower(s) {
	case "", "goods", "0":
		return 0, nil
	case "weapon", "shield", "1":
		return 1, nil
	case "armor", "2":
		return 2, nil
	case "talisman", "3":
		return 3, nil
	}
	return 0, fmt.Errorf("Use Goods, Weapon, Shield, Armor or Talisman")
}
func itemCategory(o origin, k string) string {
	if strings.HasSuffix(k, "Quantity") || strings.HasSuffix(k, "Type") {
		return ""
	}
	switch fieldGroup(k) {
	case 1:
		if strings.Contains(k, "Hand") {
			return "Weapon"
		}
		return "Armor"
	case 2:
		return "Talisman"
	case 3:
		return "Weapon"
	case 4:
		if k != "MemorySlots" {
			return "Spell"
		}
	case 5, 6:
		return "Goods"
	case 7:
		t, _ := typeNum(o.Values[k+"Type"])
		return []string{"Goods", "Weapon", "Armor", "Talisman"}[t]
	}
	return ""
}
func editValue(o *origin, k, s string) error {
	s = strings.TrimSpace(s)
	if k == "Level" {
		return fmt.Errorf("Level is calculated from attributes")
	}
	if k == "Name" || k == "Description" {
		cap := 63
		if k == "Description" {
			cap = 255
		}
		if s == "" || len(utf16.Encode([]rune(s))) > cap || strings.ContainsAny(s, "\r\n\x00") || strings.HasPrefix(s, "\"") || strings.HasPrefix(s, "'") {
			return fmt.Errorf("Use 1–%d UTF-16 units, single line, without opening quotes", cap)
		}
		o.Values[k] = s
		return nil
	}
	if s == "" {
		for _, f := range numericFields {
			if f.Key == k {
				for _, a := range statKeys {
					if k == a {
						return fmt.Errorf("Attributes cannot be inherited in the editor")
					}
				}
				delete(o.Values, k)
				return nil
			}
		}
	}
	for _, f := range numericFields {
		if k != f.Key {
			continue
		}
		if strings.HasSuffix(k, "Type") {
			n, e := typeNum(s)
			if e != nil {
				return e
			}
			s = strconv.Itoa(n)
		} else {
			n, e := number(s, f.Min, f.Max)
			if e != nil {
				return e
			}
			s = strconv.Itoa(n)
		}
		o.Values[k] = s
		// Slot assignments with a quantity get a sensible default; explicit
		// quantity edits remain independent. Clearing resets the quantity.
		if itemCategory(*o, k) != "" {
			qk := k + "Quantity"
			for _, qf := range numericFields {
				if qf.Key == qk {
					if s == "-1" {
						o.Values[qk] = "0"
					} else if q, ok := o.Values[qk]; !ok || q == "0" {
						o.Values[qk] = "1"
					}
					break
				}
			}
		}
		if l, e := level(*o); e == nil {
			o.Values["Level"] = strconv.Itoa(l)
		}
		return nil
	}
	return fmt.Errorf("Unknown field")
}
func validate(o origin, db []Item) error {
	if o.ID < 0 || o.ID > 31 {
		return fmt.Errorf("ID must be 0–31")
	}
	for _, k := range []string{"Name", "Description"} {
		v := o.Values[k]
		copyO := origin{o.ID, map[string]string{}}
		if e := editValue(&copyO, k, v); e != nil {
			return fmt.Errorf("%s: %w", k, e)
		}
	}
	l, e := level(o)
	if e != nil || l < 1 || l > 713 {
		return fmt.Errorf("Attribute sum must give level 1–713")
	}
	if o.Values["Level"] != strconv.Itoa(l) {
		return fmt.Errorf("Level does not match attributes")
	}
	seen := map[string]bool{}
	free := 0
	stones := -1
	for _, f := range numericFields {
		v, ok := o.Values[f.Key]
		if !ok {
			continue
		}
		if strings.HasSuffix(f.Key, "Type") {
			if _, e := typeNum(v); e != nil {
				return e
			}
			continue
		}
		n, e := number(v, f.Min, f.Max)
		if e != nil {
			return fmt.Errorf("%s: %w", f.Key, e)
		}
		cat := itemCategory(o, f.Key)
		if n < 0 || cat == "" {
			continue
		}
		if (strings.HasPrefix(f.Key, "Item") || strings.HasPrefix(f.Key, "Pouch")) && n == 10030 {
			return fmt.Errorf("Memory Stones belong in inventory injection")
		}
		if len(db) > 0 {
			found := false
			if cat == "Weapon" {
				if i, _, ok := encodedWeapon(db, int32(n), equippedWeaponKey(f.Key)); ok {
					if !compatibleSlot(o, f.Key, i) {
						return fmt.Errorf("%s: incompatible weapon type", f.Key)
					}
					found = true
				}
			} else {
				for _, i := range db {
					if i.Category == cat && i.ID == int32(n) {
						if !compatibleSlot(o, f.Key, i) {
							return fmt.Errorf("%s: ID %d (%s) is incompatible with this slot", f.Key, n, labelItem(i))
						}
						found = true
						break
					}
				}
			}
			if !found {
				return fmt.Errorf("%s: ID %d not found in %s table", f.Key, n, cat)
			}
		}
	}
	for i := 1; i <= 5; i++ {
		k := fmt.Sprintf("Inventory%d", i)
		id, ok := o.Values[k]
		q := 1
		if s, ok := o.Values[k+"Quantity"]; ok {
			q, _ = strconv.Atoi(s)
		}
		if !ok || id == "-1" || q == 0 {
			free++
			continue
		}
		t, _ := typeNum(o.Values[k+"Type"])
		if t != 0 && q != 1 {
			return fmt.Errorf("%s equipment quantity must be one", k)
		}
		tag := fmt.Sprintf("%d:%s", t, id)
		if seen[tag] {
			return fmt.Errorf("Duplicate inventory item %s", id)
		}
		seen[tag] = true
		if t == 0 && id == "10030" {
			stones = q
			if q > 8 {
				return fmt.Errorf("At most eight Memory Stones")
			}
		}
	}
	if s, ok := o.Values["MemorySlots"]; ok {
		m, _ := strconv.Atoi(s)
		if stones >= 0 && stones != m-2 {
			return fmt.Errorf("MemorySlots and Memory Stone quantity disagree")
		}
		if stones < 0 && m > 2 && free == 0 {
			return fmt.Errorf("Reserve an inventory entry for Memory Stones")
		}
	}
	return nil
}
func block(o origin, index int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[Origin%02d]\r\nName=%s\r\nDescription=%s\r\n", index, o.Values["Name"], o.Values["Description"])
	for _, f := range numericFields {
		if v, ok := o.Values[f.Key]; ok {
			fmt.Fprintf(&b, "%s=%s\r\n", f.Key, v)
		}
	}
	return b.String()
}
func generate(roster []origin, db []Item) (string, error) {
	if len(roster) < 1 || len(roster) > 32 || roster[0].ID >= 12 {
		return "", fmt.Errorf("Use 1–32 Origins; first ID must be native (0–11), preferably Tree Sentinel 9")
	}
	seen := map[int]bool{}
	for _, o := range roster {
		if seen[o.ID] {
			return "", fmt.Errorf("Duplicate class ID %d", o.ID)
		}
		seen[o.ID] = true
		if e := validate(o, db); e != nil {
			return "", fmt.Errorf("%s: %w", o.Values["Name"], e)
		}
	}
	var b strings.Builder
	for _, line := range strings.Split(defaultINI, "\n") {
		line = strings.TrimSpace(line)
		if line == "[Origins]" {
			break
		}
		b.WriteString(line + "\r\n")
	}
	b.WriteString("[Origins]\r\n")
	for i, o := range roster {
		fmt.Fprintf(&b, "Slot%02d=%d\r\n", i, o.ID)
	}
	for i, o := range roster {
		b.WriteString("\r\n" + block(o, i))
	}
	return b.String(), nil
}
func iniBytes(s string) []byte {
	v := utf16.Encode([]rune(s))
	b := make([]byte, 2+2*len(v))
	b[0] = 255
	b[1] = 254
	for i, n := range v {
		binary.LittleEndian.PutUint16(b[2+i*2:], n)
	}
	return b
}
