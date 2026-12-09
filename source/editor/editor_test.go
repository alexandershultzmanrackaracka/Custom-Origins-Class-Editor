package main

import (
	"os"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestEditorDefaults(t *testing.T) {
	r := parseDefaults()
	if len(r) != 3 || r[0].ID != 9 || r[1].ID != 14 || r[2].ID != 15 {
		t.Fatal(r)
	}
	for _, o := range r {
		if e := validate(o, nil); e != nil {
			t.Fatal(e)
		}
	}
	s, e := generate(r, nil)
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(s, "Slot00=9\r\nSlot01=14\r\nSlot02=15") || strings.Contains(s, "VisibleOrigins=") {
		t.Fatal(s)
	}
	for i, o := range r {
		if !strings.Contains(s, block(o, i)) {
			t.Fatal("block lost")
		}
	}
	if len(numericFields) != 87 {
		t.Fatal(len(numericFields))
	}
	seen := map[string]bool{}
	for g := range groups {
		for _, k := range groupKeys(g) {
			if seen[k] {
				t.Fatal(k)
			}
			seen[k] = true
		}
	}
	if len(seen) != 89 {
		t.Fatal(len(seen))
	}
}
func TestEditorValidation(t *testing.T) {
	o := newOrigin(12)
	if e := editValue(&o, "Vigor", "20"); e != nil || o.Values["Level"] != "11" {
		t.Fatal(e, o)
	}
	if editValue(&o, "Vigor", "100") == nil {
		t.Fatal("accepted 100")
	}
	if editValue(&o, "Name", strings.Repeat("😀", 32)) == nil {
		t.Fatal("UTF16 overflow")
	}
	if len(iniBytes("😀")) != 2+2*len(utf16.Encode([]rune("😀"))) {
		t.Fatal("encoding")
	}
	o.Values["MemorySlots"] = "5"
	o.Values["Inventory1"] = "10030"
	o.Values["Inventory1Quantity"] = "2"
	if validate(o, nil) == nil {
		t.Fatal("incorrect memory count")
	}
	o.Values["Inventory1Quantity"] = "3"
	if e := validate(o, nil); e != nil {
		t.Fatal(e)
	}
	o.Values["Inventory2"] = "2000000"
	o.Values["Inventory2Type"] = "Weapon"
	o.Values["Inventory2Quantity"] = "2"
	if validate(o, nil) == nil {
		t.Fatal("gear qty")
	}
	o.Values["Inventory2Quantity"] = "1"
	if e := validate(o, nil); e != nil {
		t.Fatal(e)
	}
	r := parseDefaults()
	r = append(r, newOrigin(12))
	if _, e := generate(r, nil); e != nil {
		t.Fatal(e)
	}
	r[3].ID = 9
	if _, e := generate(r, nil); e == nil {
		t.Fatal("duplicate")
	}
	r[0].ID = 31
	if _, e := generate(r, nil); e == nil {
		t.Fatal("synthetic initial")
	}
}
func TestEditorActualRegulation(t *testing.T) {
	p := os.Getenv("ORIGINS_TEST_REG")
	if p == "" {
		t.Skip("set ORIGINS_TEST_REG")
	}
	db, e := regulation(p)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("%d rows", len(db))
	if _, e = generate(parseDefaults(), db); e != nil {
		t.Fatal(e)
	}
}
