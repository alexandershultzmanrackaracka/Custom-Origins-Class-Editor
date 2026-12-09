package main

import (
	"bytes"
	"compress/zlib"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"originscreator/zstd"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf16"
)

const maxSize = 256 * 1024 * 1024

var le = binary.LittleEndian
var be = binary.BigEndian

func span(b []byte, o, n uint64) ([]byte, error) {
	if o > uint64(len(b)) || n > uint64(len(b))-o {
		return nil, fmt.Errorf("invalid file range %d+%d", o, n)
	}
	return b[o : o+n], nil
}
func utf(b []byte, o uint64) (string, error) {
	if o >= uint64(len(b)) {
		return "", fmt.Errorf("invalid text offset")
	}
	a := []uint16{}
	for i := o; i+1 < uint64(len(b)); i += 2 {
		v := le.Uint16(b[i : i+2])
		if v == 0 {
			return string(utf16.Decode(a)), nil
		}
		a = append(a, v)
	}
	return "", fmt.Errorf("unterminated text")
}
func readFile(p string) ([]byte, error) {
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, maxSize+1))
	if len(b) > maxSize {
		return nil, fmt.Errorf("file too large")
	}
	return b, e
}
func dcx(b []byte) ([]byte, error) {
	if len(b) < 4 || string(b[:4]) != "DCX\x00" {
		return b, nil
	}
	if len(b) < 76 || string(b[24:28]) != "DCS\x00" || string(b[36:40]) != "DCP\x00" || string(b[68:72]) != "DCA\x00" {
		return nil, fmt.Errorf("unsupported DCX header")
	}
	n, m := uint64(be.Uint32(b[28:32])), uint64(be.Uint32(b[32:36]))
	if n == 0 || n > maxSize {
		return nil, fmt.Errorf("invalid decompressed size")
	}
	p, e := span(b, 68+uint64(be.Uint32(b[72:76])), m)
	if e != nil {
		return nil, e
	}
	var out []byte
	switch string(b[40:44]) {
	case "ZSTD":
		out, e = io.ReadAll(io.LimitReader(zstd.NewReader(bytes.NewReader(p)), int64(n)+1))
	case "KRAK":
		out, e = kraken(p, int(n))
	case "DFLT":
		var r io.ReadCloser
		r, e = zlib.NewReader(bytes.NewReader(p))
		if e == nil {
			out, e = io.ReadAll(io.LimitReader(r, int64(n)+1))
			r.Close()
		}
	default:
		return nil, fmt.Errorf("unsupported DCX codec %q", b[40:44])
	}
	if e != nil {
		return nil, e
	}
	if uint64(len(out)) != n {
		return nil, fmt.Errorf("DCX size mismatch")
	}
	return out, nil
}

type binderEntry struct {
	name string
	id   int32
	data []byte
}

func binder(b []byte) ([]binderEntry, error) {
	if len(b) < 64 || string(b[:4]) != "BND4" || b[9] != 0 || b[48] != 1 {
		return nil, fmt.Errorf("expected little-endian Unicode BND4")
	}
	count := uint64(le.Uint32(b[12:16]))
	hs := le.Uint64(b[32:40])
	if count > 100000 || (hs != 36 && hs != 40) {
		return nil, fmt.Errorf("unsupported BND4 header size %d, count %d", hs, count)
	}
	entries := make([]binderEntry, 0, count)
	for i := uint64(0); i < count; i++ {
		h, e := span(b, 64+i*hs, hs)
		if e != nil {
			return nil, e
		}
		size, raw := le.Uint64(h[8:16]), le.Uint64(h[16:24])
		var off uint64
		var id, no uint32
		if hs == 36 {
			off = uint64(le.Uint32(h[24:28]))
			id = le.Uint32(h[28:32])
			no = le.Uint32(h[32:36])
		} else {
			off = le.Uint64(h[24:32])
			id = le.Uint32(h[32:36])
			no = le.Uint32(h[36:40])
		}
		name, e := utf(b, uint64(no))
		if e != nil {
			return nil, e
		}
		p, e := span(b, off, size)
		if e != nil {
			return nil, e
		}
		if size != raw {
			if len(p) >= 4 && string(p[:4]) == "DCX\x00" {
				p, e = dcx(p)
			} else {
				r, err := zlib.NewReader(bytes.NewReader(p))
				if err != nil {
					return nil, err
				}
				p, e = io.ReadAll(io.LimitReader(r, maxSize+1))
				r.Close()
			}
			if e != nil {
				return nil, e
			}
			if uint64(len(p)) != raw {
				return nil, fmt.Errorf("binder entry size mismatch: %s", name)
			}
		}
		entries = append(entries, binderEntry{strings.ReplaceAll(name, "\\", "/"), int32(id), p})
	}
	return entries, nil
}

type Item struct {
	Category     string
	ID           int32
	Name         string
	NameSource   string
	NameRejected bool // Explicit internal/placeholder name in an FMG.
	// SpellGoods is true only for a matching spell-type EquipParamGoods row.
	SpellGoods                                bool
	Group, Subtype, Ammo                      string
	Classified, QuickEquip                    bool
	IconID, IconFemale                        uint16
	WeaponMetadata, Infusable, AffinityFamily bool
	WeaponOrigin, ReinforceType               int32
	UpgradeMask                               uint32
	Weight                                    float64
	WeightKnown, RequirementsKnown            bool
	Requirements                              [5]uint8
	MemoryCost                                uint8
	LoadCurve                                 *equipCurve
}

var tables = map[string]string{"EquipParamWeapon.param": "Weapon", "EquipParamProtector.param": "Armor", "EquipParamAccessory.param": "Talisman", "EquipParamGoods.param": "Goods", "Magic.param": "Spell"}

func regulation(path string) ([]Item, error) {
	b, e := readFile(path)
	if e != nil {
		return nil, e
	}
	if len(b) < 4 {
		return nil, fmt.Errorf("empty file")
	}
	if string(b[:4]) != "DCX\x00" && string(b[:4]) != "BND4" {
		if len(b) < 32 || (len(b)-16)%16 != 0 {
			return nil, fmt.Errorf("invalid regulation length")
		}
		key, _ := hex.DecodeString("99BFFC366A6BC8C6F5827D093602D676C42892A01C207FB024D3AF4E493FEF99")
		c, _ := aes.NewCipher(key)
		iv := b[:16]
		out := make([]byte, len(b)-16)
		cipher.NewCBCDecrypter(c, iv).CryptBlocks(out, b[16:])
		b = out
		if string(b[:4]) != "DCX\x00" {
			return nil, fmt.Errorf("not an Elden Ring regulation or unsupported encryption")
		}
	}
	b, e = dcx(b)
	if e != nil {
		return nil, e
	}
	en, e := binder(b)
	if e != nil {
		return nil, e
	}
	var items []Item
	seen := map[string]bool{}
	spellGoods := map[int32]bool{}
	reinforcement := map[int32]bool{}
	var loadCurve *equipCurve
	for _, v := range en {
		if filepath.Base(v.name) == "CalcCorrectGraph.param" {
			loadCurve = readEquipCurve(v.data)
			continue
		}
		if filepath.Base(v.name) == "ReinforceParamWeapon.param" {
			p := v.data
			if len(p) >= 64 && p[44] == 0 && p[45]&4 != 0 {
				n := int(le.Uint16(p[10:12]))
				if 64+n*24 <= len(p) {
					for i := 0; i < n; i++ {
						h := p[64+i*24 : 64+(i+1)*24]
						off := le.Uint64(h[8:16])
						if off < uint64(len(p)) {
							reinforcement[int32(le.Uint32(h))] = true
						}
					}
				}
			}
			continue
		}
		cat, ok := tables[filepath.Base(v.name)]
		if !ok {
			continue
		}
		if seen[cat] {
			return nil, fmt.Errorf("duplicate parameter table %s", cat)
		}
		seen[cat] = true
		p := v.data
		if len(p) < 64 || p[44] != 0 || p[45]&4 == 0 {
			return nil, fmt.Errorf("unsupported PARAM layout %s", cat)
		}
		n := int(le.Uint16(p[10:12]))
		if 64+n*24 > len(p) {
			return nil, fmt.Errorf("truncated PARAM rows")
		}
		ids := map[int32]bool{}
		for i := 0; i < n; i++ {
			h := p[64+i*24 : 64+(i+1)*24]
			id := int32(le.Uint32(h))
			off := le.Uint64(h[8:16])
			if off >= uint64(len(p)) || ids[id] {
				return nil, fmt.Errorf("invalid/duplicate row %s %d", cat, id)
			}
			ids[id] = true
			if id >= 0 {
				v := Item{Category: cat, ID: id}
				// Parameter rows are fixed-stride; verify stride and bounds, including final row.
				if n > 1 {
					first := le.Uint64(p[72:80])
					second := le.Uint64(p[96:104])
					if second > first && off == first+uint64(i)*(second-first) {
						if row, err := span(p, off, second-first); err == nil {
							classifyRow(&v, row)
							iconFields(&v, row)
							weaponFields(&v, row)
							equipmentFields(&v, row)
						}
					}
				}
				if v.Category == "Goods" && v.SpellGoods {
					spellGoods[id] = true
				}
				items = append(items, v)
			}
		}
	}
	if len(seen) != 5 {
		return nil, fmt.Errorf("missing item parameter tables: %d/5", len(seen))
	}
	spellGroups := map[int32]string{}
	for _, v := range items {
		if v.Category == "Goods" && v.SpellGoods {
			spellGroups[v.ID] = v.Group
		}
	}
	for i := range items {
		items[i].LoadCurve = loadCurve
		if items[i].Category == "Spell" {
			items[i].Group = "Magic"
			items[i].Subtype = "Spell"
			if g := spellGroups[items[i].ID]; g != "" {
				items[i].Group = g
				items[i].Subtype = g
			}
			items[i].SpellGoods = spellGoods[items[i].ID]
		}
	}
	attachSpellIcons(items)
	attachWeaponData(items, reinforcement)
	sort.Slice(items, func(i, j int) bool {
		if items[i].Category != items[j].Category {
			return items[i].Category < items[j].Category
		}
		return items[i].ID < items[j].ID
	})
	return items, nil
}
func fmg(b []byte) (map[int32]string, error) {
	if len(b) < 40 || b[0] != 0 || b[1] != 0 || b[2] != 2 || b[3] != 0 {
		return nil, fmt.Errorf("unsupported FMG version (expected ER v2 LE)")
	}
	groups, count := uint64(le.Uint32(b[12:16])), uint64(le.Uint32(b[16:20]))
	start := le.Uint64(b[24:32])
	if groups > 100000 || count > 1000000 {
		return nil, fmt.Errorf("invalid FMG counts")
	}
	if _, e := span(b, 40, 16*groups); e != nil {
		return nil, e
	}
	if _, e := span(b, start, count*8); e != nil {
		return nil, e
	}
	out := map[int32]string{}
	for g := uint64(0); g < groups; g++ {
		h := b[40+16*g : 56+16*g]
		ix := uint64(le.Uint32(h))
		first, last := int64(int32(le.Uint32(h[4:]))), int64(int32(le.Uint32(h[8:])))
		if last < first || uint64(last-first+1) > count || ix > count-uint64(last-first+1) {
			return nil, fmt.Errorf("invalid FMG group")
		}
		for id := first; id <= last; id++ {
			o := le.Uint64(b[start+8*ix:])
			ix++
			if o == 0 {
				continue
			}
			s, e := utf(b, o)
			if e != nil {
				return nil, e
			}
			if strings.TrimSpace(s) != "" {
				out[int32(id)] = s
			}
		}
	}
	return out, nil
}
func nameTable(name string) (string, int) {
	s := strings.ToLower(filepath.Base(name))
	s = strings.TrimSuffix(s, ".fmg")
	suffix := 0
	for _, v := range []struct {
		s string
		n int
	}{{"_dlc01", 1}, {"_dlc02", 2}, {"_dlc1", 1}, {"_dlc2", 2}} {
		if strings.HasSuffix(s, v.s) {
			s = strings.TrimSuffix(s, v.s)
			suffix = v.n
			break
		}
	}
	return map[string]string{"weaponname": "Weapon", "protectorname": "Armor", "accessoryname": "Talisman", "goodsname": "Goods", "magicname": "Spell"}[s], suffix
}

type Names map[string]map[int32]nameVal
type nameVal struct {
	Text, Source string
	Priority     int
}

// A nonempty FMG string is not necessarily a playable item name. The game
// explicitly marks many unused rows with [ERROR], including named prototypes.
func usableItemName(text string) bool {
	s := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), "\ufeff")))
	if s == "" || strings.Contains(s, "[error]") || s == "error" || strings.HasPrefix(s, "error:") || strings.HasPrefix(s, "error ") {
		return false
	}
	switch s {
	case "dummy", "unused", "debug", "test", "placeholder", "unknown", "null", "none", "<null>", "???", "?":
		return false
	}
	for _, prefix := range []string{"[dummy]", "[unused]", "[debug]", "[test]", "[placeholder]"} {
		if strings.HasPrefix(s, prefix) {
			return false
		}
	}
	return true
}

func loadNames(path string) (Names, error) {
	b, e := readFile(path)
	if e != nil {
		return nil, e
	}
	return loadNamesBytes(b, filepath.Base(path))
}
func loadNamesBytes(b []byte, source string) (Names, error) {
	b, e := dcx(b)
	if e != nil {
		return nil, e
	}
	en, e := binder(b)
	if e != nil {
		return nil, e
	}
	out := Names{}
	found := 0
	for _, v := range en {
		cat, dlc := nameTable(v.name)
		if cat == "" {
			continue
		}
		p, e := dcx(v.data)
		if e != nil {
			return nil, e
		}
		m, e := fmg(p)
		if e != nil {
			return nil, fmt.Errorf("%s: %w", v.name, e)
		}
		found++
		if out[cat] == nil {
			out[cat] = map[int32]nameVal{}
		}
		for id, s := range m {
			old, ok := out[cat][id]
			if !ok || (usableItemName(s) && !usableItemName(old.Text)) || (usableItemName(s) == usableItemName(old.Text) && dlc >= old.Priority) {
				out[cat][id] = nameVal{s, source + " / " + filepath.Base(v.name), dlc}
			}
		}
	}
	if found == 0 {
		return nil, fmt.Errorf("no supported item-name FMGs found")
	}
	return out, nil
}
func mergeNames(a, b Names) {
	for cat, mm := range b {
		if a[cat] == nil {
			a[cat] = map[int32]nameVal{}
		}
		for id, n := range mm {
			if old, ok := a[cat][id]; !ok || usableItemName(n.Text) || !usableItemName(old.Text) {
				a[cat][id] = n
			}
		}
	}
}

// These ER goods types identify spell inventory entries (including DLC variants).
func isSpellGoodsType(t byte) bool { return t == 5 || t == 16 || t == 17 || t == 18 }

func applyNames(items []Item, n Names) int {
	count := 0
	for i := range items {
		v := &items[i]
		v.Name = ""
		v.NameSource = ""
		v.NameRejected = false
		x, ok := n[v.Category][v.ID]
		// The Magic row ID remains the exported ID. Only borrow text from a
		// matching, verified spell goods row; never use arbitrary goods names.
		if (!ok || !usableItemName(x.Text)) && v.Category == "Spell" && v.SpellGoods {
			if g, found := n["Goods"][v.ID]; found {
				x, ok = g, true
			}
		}
		if ok && !usableItemName(x.Text) && strings.TrimSpace(x.Text) != "" {
			v.NameRejected = true
		}
		if ok && usableItemName(x.Text) {
			v.Name = strings.TrimSpace(x.Text)
			v.NameSource = x.Source
			count++
		}
	}
	return count
}
func search(items []Item, q, cat string, named bool) []Item {
	q = strings.ToLower(strings.TrimSpace(q))
	out := []Item{}
	for _, v := range items {
		if cat != "All" && cat != v.Category || named && v.Name == "" {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(v.Name), q) || strings.Contains(fmt.Sprint(v.ID), q) {
			out = append(out, v)
		}
	}
	return out
}
