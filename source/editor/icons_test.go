package main

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"
)

func testDDS() []byte {
	b := make([]byte, 128+32)
	copy(b, "DDS ")
	le.PutUint32(b[4:], 124)
	le.PutUint32(b[12:], 4)
	le.PutUint32(b[16:], 8)
	copy(b[84:], "DXT5")
	for i, c := range []uint16{0xf800, 0x07e0} {
		p := b[128+i*16:]
		p[0] = 255
		p[1] = 0
		le.PutUint16(p[8:], c)
	}
	return b
}
func testTPF() []byte {
	name := utf16.Encode([]rune("SB_Icon_03_A"))
	d := testDDS()
	start := 36 + 2*(len(name)+1)
	b := make([]byte, start+len(d))
	copy(b, "TPF\x00")
	le.PutUint32(b[8:], 1)
	b[14] = 1
	le.PutUint32(b[16:], uint32(start))
	le.PutUint32(b[20:], uint32(len(d)))
	le.PutUint32(b[28:], 36)
	for i, v := range name {
		le.PutUint16(b[36+i*2:], v)
	}
	copy(b[start:], d)
	return b
}
func testLayout() []byte {
	return []byte(`<TextureAtlas imagePath="SB_Icon_03_A.png"><SubTexture name="MENU_ItemIcon_10000.png" x="0" y="0" width="4" height="4" half="0"/><SubTexture name="MENU_ItemIcon_10688.png" x="4" y="0" width="4" height="4" half="0"/></TextureAtlas>`)
}
func TestIconPackedAtlas(t *testing.T) {
	root := t.TempDir()
	p := "/menu/hi/01_common.sblytbnd.dcx"
	q := "/menu/hi/01_common.tpf.dcx"
	for i, x := range []struct {
		p string
		b []byte
	}{{p, fakeBinder("SB_Icon_03_A.layout", testLayout())}, {q, testTPF()}} {
		a, d := makePacked(x.p, x.b)
		stem := []string{"Data0", "DLC"}[i]
		put(t, filepath.Join(root, stem+".bhd"), a)
		put(t, filepath.Join(root, stem+".bdt"), d)
	}
	l, e := loadIconLibrary(root)
	if e != nil || len(l.tiles) != 2 {
		t.Fatal(l, e)
	}
	for id, want := range map[uint16]color.NRGBA{10000: {255, 0, 0, 255}, 10688: {0, 255, 0, 255}} {
		im, e := l.get(id)
		if e != nil || im.NRGBAAt(1, 1) != want {
			t.Fatal(id, e, im)
		}
		again, e := l.get(id)
		if e != nil || again != im {
			t.Fatal("cache")
		}
	}
	if _, e = l.get(42); e == nil {
		t.Fatal("missing icon")
	}
	put(t, filepath.Join(root, "menu", "hi", "01_common.tpf.dcx"), []byte("damaged"))
	if _, e = loadIconLibrary(root); e == nil {
		t.Fatal("bad loose override ignored")
	}
}
func TestIconDDSBoundsAndAlpha(t *testing.T) {
	d := testDDS()
	for _, r := range []image.Rectangle{image.Rect(-1, 0, 4, 4), image.Rect(0, 0, 9, 4), image.Rect(0, 0, 0, 0)} {
		if _, e := decodeDDSTile(d, r); e == nil {
			t.Fatal(r)
		}
	}
	if _, e := decodeDDSTile(d[:129], image.Rect(0, 0, 4, 4)); e == nil {
		t.Fatal("truncated")
	}
	d[128] = 0
	d[129] = 255
	im, e := decodeDDSTile(d, image.Rect(1, 1, 6, 3))
	if e != nil || im.NRGBAAt(0, 0).A != 0 || im.NRGBAAt(4, 0).G != 255 {
		t.Fatal(im, e)
	}
}
func TestActualIconIDs(t *testing.T) {
	p := os.Getenv("REG_TEST")
	if p == "" {
		t.Skip("REG_TEST unset")
	}
	db, e := regulation(p)
	if e != nil {
		t.Fatal(e)
	}
	counts := map[string]int{}
	m := map[string]map[int32]Item{}
	for _, v := range db {
		if m[v.Category] == nil {
			m[v.Category] = map[int32]Item{}
		}
		m[v.Category][v.ID] = v
		if v.IconID != 0 && v.IconID != 65535 {
			counts[v.Category]++
		}
	}
	for _, v := range []struct {
		c    string
		id   int32
		icon uint16
	}{{"Weapon", 1000000, 10000}, {"Weapon", 18080000, 10688}, {"Armor", 100000, 13070}, {"Goods", 4000, 6000}, {"Spell", 4000, 6000}, {"Goods", 10030, 553}} {
		if m[v.c][v.id].IconID != v.icon {
			t.Fatal(v, m[v.c][v.id])
		}
	}
	for _, c := range []string{"Weapon", "Armor", "Talisman", "Goods", "Spell"} {
		if counts[c] == 0 {
			t.Fatal("no icons", c)
		}
	}
	t.Logf("Nonzero/non-sentinel icon IDs by category: %v", counts)
	t.Logf("Sample talisman 1000: %v", m["Talisman"][1000])
}
func TestIconLayoutUTF16(t *testing.T) {
	s := `<?xml version="1.0" encoding="UTF-16"?>` + string(testLayout())
	b := []byte{0xff, 0xfe}
	for _, v := range utf16.Encode([]rune(s)) {
		b = append(b, byte(v), byte(v>>8))
	}
	m := map[uint16]iconTile{}
	if e := parseLayout(b, "other.layout", m); e != nil || len(m) != 2 {
		t.Fatal(m, e)
	}
}
func TestMenuBinderWithoutCompression(t *testing.T) {
	name := utf16.Encode([]rune("SB_Icon_03_A.layout"))
	p := testLayout()
	off := 64 + 28 + 2*(len(name)+1)
	b := make([]byte, off+len(p))
	copy(b, "BND4")
	b[10] = 1
	b[48] = 1
	b[49] = 0x70
	le.PutUint32(b[12:], 1)
	le.PutUint64(b[32:], 28)
	le.PutUint64(b[72:], uint64(len(p)))
	le.PutUint32(b[80:], uint32(off))
	le.PutUint32(b[88:], 92)
	for i, v := range name {
		le.PutUint16(b[92+i*2:], v)
	}
	copy(b[off:], p)
	en, e := layoutEntries(b)
	if e != nil || len(en) != 1 || string(en[0].data) != string(p) {
		t.Fatal(en, e)
	}
}
