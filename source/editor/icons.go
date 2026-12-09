package main

import (
	"bytes"
	"compress/zlib"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"
)

// PC icon IDs from Paramdex ER layouts; only use known row strides.
func iconFields(v *Item, p []byte) {
	off := -1
	switch v.Category {
	case "Weapon":
		if len(p) == 664 {
			off = 0xbe
		}
	case "Armor":
		if len(p) == 416 {
			off = 0xa6
			v.IconFemale = le.Uint16(p[0xa8:])
		}
	case "Goods":
		if len(p) == 176 {
			off = 0x30
		}
	case "Talisman":
		if len(p) == 96 {
			off = 0x26
		}
	}
	if off >= 0 {
		v.IconID = le.Uint16(p[off:])
	}
}
func attachSpellIcons(items []Item) {
	ids := map[int32]uint16{}
	for _, v := range items {
		if v.Category == "Goods" && v.SpellGoods {
			ids[v.ID] = v.IconID
		}
	}
	for i := range items {
		if items[i].Category == "Spell" {
			items[i].IconID = ids[items[i].ID]
		}
	}
}

// Only the two menu files are fetched, never the entire game archive.
func menuResources(root string, paths []string) (map[string][]byte, []string) {
	out := map[string][]byte{}
	var errs []string
	for _, p := range paths {
		local := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(p, "/")))
		if regularFile(local) {
			b, e := readFile(local)
			if e != nil {
				errs = append(errs, e.Error())
			} else {
				out[p] = b
			}
		}
	}
	for _, a := range archiveOrder {
		wanted := map[uint64]bool{}
		for _, p := range paths {
			if _, ok := out[p]; !ok && !regularFile(filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(p, "/")))) {
				wanted[archiveHash(p)] = true
			}
		}
		if len(wanted) == 0 {
			break
		}
		if !regularFile(filepath.Join(root, a+".bhd")) || !regularFile(filepath.Join(root, a+".bdt")) {
			continue
		}
		ix, e := openPackedIndex(root, a, wanted)
		if e != nil {
			errs = append(errs, a+": "+e.Error())
			continue
		}
		if len(ix.entries) == 0 {
			continue
		}
		f, e := os.Open(filepath.Join(root, a+".bdt"))
		if e != nil {
			errs = append(errs, e.Error())
			continue
		}
		st, e := f.Stat()
		if e == nil {
			for _, p := range paths {
				if !wanted[archiveHash(p)] {
					continue
				}
				if ent, ok := ix.entries[archiveHash(p)]; ok {
					b, e := ix.readEntry(f, uint64(st.Size()), ent)
					if e != nil {
						errs = append(errs, p+": "+e.Error())
					} else {
						out[p] = b
					}
				}
			}
		}
		f.Close()
	}
	return out, errs
}

type iconTile struct {
	texture string
	rect    image.Rectangle
}
type iconLibrary struct {
	tiles    map[uint16]iconTile
	textures map[string][]byte
	cache    map[uint16]*image.NRGBA
	order    []uint16
}

func textureKey(s string) string {
	s = filepath.Base(strings.ReplaceAll(s, "\\", "/"))
	s = strings.ToLower(s)
	for _, e := range []string{".layout", ".dds", ".png", ".tga"} {
		s = strings.TrimSuffix(s, e)
	}
	return s
}
func parseLayout(b []byte, fallback string, out map[uint16]iconTile) error {
	// XML may be UTF-8 or UTF-16LE with BOM. Decoder receives UTF-8.
	if len(b) > 2 && b[0] == 0xff && b[1] == 0xfe {
		a := make([]uint16, (len(b)-2)/2)
		for i := range a {
			a[i] = le.Uint16(b[2+i*2:])
		}
		b = []byte(string(utf16.Decode(a)))

	}
	b = bytes.TrimRight(b, "\x00")
	d := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})))
	d.CharsetReader = func(c string, r io.Reader) (io.Reader, error) {
		if strings.EqualFold(c, "utf-16") || strings.EqualFold(c, "utf-16le") || strings.EqualFold(c, "utf-8") {
			return r, nil
		}
		return nil, fmt.Errorf("unsupported layout encoding %s", c)
	}
	tex := textureKey(fallback)
	for {
		t, e := d.Token()
		if e != nil {
			if e == io.EOF {
				return nil
			}
			return e
		}
		s, ok := t.(xml.StartElement)
		if !ok {
			continue
		}
		a := map[string]string{}
		for _, v := range s.Attr {
			a[strings.ToLower(v.Name.Local)] = v.Value
		}
		if strings.EqualFold(s.Name.Local, "TextureAtlas") {
			if a["imagepath"] != "" {
				tex = textureKey(a["imagepath"])
			}
		}
		if !strings.EqualFold(s.Name.Local, "SubTexture") {
			continue
		}
		n := strings.ToLower(a["name"])
		if !strings.HasPrefix(n, "menu_itemicon_") {
			continue
		}
		id, e := strconv.ParseUint(strings.TrimSuffix(strings.TrimPrefix(n, "menu_itemicon_"), ".png"), 10, 16)
		if e != nil {
			continue
		}
		var v [4]int
		valid := true
		for i, k := range []string{"x", "y", "width", "height"} {
			v[i], e = strconv.Atoi(a[k])
			if e != nil || v[i] < 0 || v[i] > 16384 {
				valid = false
			}
		}
		if !valid || v[2] == 0 || v[3] == 0 {
			continue
		}
		out[uint16(id)] = iconTile{tex, image.Rect(v[0], v[1], v[0]+v[2], v[1]+v[3])}
	}
}
func parseTPF(b []byte) (map[string][]byte, error) {
	b, e := dcx(b)
	if e != nil {
		return nil, e
	}
	if len(b) < 16 || string(b[:4]) != "TPF\x00" || b[12] != 0 {
		return nil, fmt.Errorf("expected PC TPF")
	}
	n := int(le.Uint32(b[8:]))
	if n < 0 || n > 10000 {
		return nil, fmt.Errorf("invalid TPF count")
	}
	out := map[string][]byte{}
	off := uint64(16)
	for i := 0; i < n; i++ {
		h, e := span(b, off, 20)
		if e != nil {
			return nil, e
		}
		off += 20
		if le.Uint32(h[16:]) != 0 {
			f, e := span(b, off, 8)
			if e != nil {
				return nil, e
			}
			n := uint64(le.Uint32(f[4:]))
			if n%4 != 0 {
				return nil, fmt.Errorf("invalid TPF float metadata")
			}
			if _, e = span(b, off+8, n); e != nil {
				return nil, e
			}
			off += 8 + n
		}
		no := uint64(le.Uint32(h[12:]))
		var name string
		if b[14] == 1 {
			name, e = utf(b, no)
		} else {
			if no >= uint64(len(b)) {
				return nil, fmt.Errorf("TPF name offset")
			}
			end := bytes.IndexByte(b[no:], 0)
			if end < 0 {
				return nil, fmt.Errorf("TPF name termination")
			}
			name = string(b[no : no+uint64(end)])
		}
		if e != nil {
			return nil, e
		}
		if !strings.HasPrefix(textureKey(name), "sb_icon") {
			continue
		}
		p, e := span(b, uint64(le.Uint32(h)), uint64(le.Uint32(h[4:])))
		if e != nil {
			return nil, e
		}
		if h[11] >= 2 {
			p, e = dcx(p)
			if e != nil {
				continue
			}
		}
		if len(p) >= 4 && string(p[:4]) == "DDS " {
			out[textureKey(name)] = p
		}
	}
	return out, nil
}

// Menu binders may omit ID or compression fields, unlike regulation binders.
func layoutEntries(b []byte) ([]binderEntry, error) {
	if len(b) < 64 || string(b[:4]) != "BND4" || b[9] != 0 {
		return nil, fmt.Errorf("unsupported menu BND4")
	}
	if b[49] == 0 {
		return binder(b)
	} // legacy fixture/known fixed layouts
	f := b[49]
	if b[10] != 0 && !(f&1 != 0 && f&128 == 0) {
		f = bits.Reverse8(f)
	}
	if f&1 != 0 || f&12 == 0 {
		return nil, fmt.Errorf("menu binder has unsupported format %02x", f)
	}
	hs := uint64(16)
	if f&32 != 0 {
		hs += 8
	}
	if f&16 != 0 {
		hs += 8
	} else {
		hs += 4
	}
	if f&2 != 0 {
		hs += 4
	}
	hs += 4
	if f == 4 {
		hs += 8
	}
	n := uint64(le.Uint32(b[12:]))
	if n > 100000 || hs != le.Uint64(b[32:]) {
		return nil, fmt.Errorf("invalid menu binder header size")
	}
	out := []binderEntry{}
	for i := uint64(0); i < n; i++ {
		h, e := span(b, 64+i*hs, hs)
		if e != nil {
			return nil, e
		}
		sz := le.Uint64(h[8:])
		o := 16
		raw := sz
		if f&32 != 0 {
			raw = le.Uint64(h[o:])
			o += 8
		}
		var off uint64
		if f&16 != 0 {
			off = le.Uint64(h[o:])
			o += 8
		} else {
			off = uint64(le.Uint32(h[o:]))
			o += 4
		}
		if f&2 != 0 {
			o += 4
		}
		no := uint64(le.Uint32(h[o:]))
		var name string
		if b[48] == 1 {
			name, e = utf(b, no)
		} else {
			if no >= uint64(len(b)) {
				return nil, fmt.Errorf("bad layout name offset")
			}
			z := bytes.IndexByte(b[no:], 0)
			if z < 0 {
				return nil, fmt.Errorf("unterminated layout name")
			}
			name = string(b[no : no+uint64(z)])
		}
		if e != nil {
			return nil, e
		}
		if !strings.Contains(strings.ToLower(name), "sb_icon") || !strings.HasSuffix(strings.ToLower(name), ".layout") {
			continue
		}
		p, e := span(b, off, sz)
		if e != nil {
			return nil, e
		}
		flag := h[0]
		if b[10] != 0 {
			flag = bits.Reverse8(flag)
		}
		if flag&1 != 0 {
			if len(p) >= 4 && string(p[:4]) == "DCX\x00" {
				p, e = dcx(p)
			} else {
				var r io.ReadCloser
				r, e = zlib.NewReader(bytes.NewReader(p))
				if e == nil {
					p, e = io.ReadAll(io.LimitReader(r, maxSize+1))
					r.Close()
				}
			}
			if e != nil {
				return nil, e
			}
			if f&32 != 0 && uint64(len(p)) != raw {
				return nil, fmt.Errorf("layout entry size mismatch")
			}
		}
		out = append(out, binderEntry{name: name, data: p})
	}
	return out, nil
}

func loadIconLibrary(root string) (*iconLibrary, error) {
	var problems []string
	for _, quality := range []string{"hi", "lo"} {
		base := "/menu/" + quality + "/01_common"
		p, q := base+".sblytbnd.dcx", base+".tpf.dcx"
		m, errs := menuResources(root, []string{p, q})
		problems = append(problems, errs...)
		if len(m[p]) == 0 || len(m[q]) == 0 {
			problems = append(problems, quality+": missing common layout or texture binder")
			continue
		}
		raw, e := dcx(m[p])
		if e != nil {
			problems = append(problems, e.Error())
			continue
		}
		entries, e := layoutEntries(raw)
		if e != nil {
			problems = append(problems, e.Error())
			continue
		}
		lib := &iconLibrary{tiles: map[uint16]iconTile{}, cache: map[uint16]*image.NRGBA{}}
		for _, entry := range entries {
			if strings.Contains(strings.ToLower(entry.name), "sb_icon") && strings.HasSuffix(strings.ToLower(entry.name), ".layout") {
				if e := parseLayout(entry.data, entry.name, lib.tiles); e != nil {
					problems = append(problems, e.Error())
				}
			}
		}
		lib.textures, e = parseTPF(m[q])
		if e != nil {
			problems = append(problems, e.Error())
			continue
		}
		for id, t := range lib.tiles {
			if _, ok := lib.textures[t.texture]; !ok {
				delete(lib.tiles, id)
			}
		}
		if len(lib.tiles) > 0 {
			return lib, nil
		}
		problems = append(problems, quality+": no matched icon tiles")
	}
	return nil, fmt.Errorf("Icon resources unavailable: %s", strings.Join(problems, "; "))
}
func (l *iconLibrary) get(id uint16) (*image.NRGBA, error) {
	if img := l.cache[id]; img != nil {
		return img, nil
	}
	t, ok := l.tiles[id]
	if !ok {
		return nil, fmt.Errorf("icon %d is not in the atlas", id)
	}
	img, e := decodeDDSTile(l.textures[t.texture], t.rect)
	if e != nil {
		return nil, e
	}
	if len(l.order) >= 128 {
		delete(l.cache, l.order[0])
		l.order = l.order[1:]
	}
	l.order = append(l.order, id)
	l.cache[id] = img
	return img, nil
}

// Decode just the blocks intersecting the requested tile, not the whole atlas.
func rgb565(v uint16) color.NRGBA {
	r, g, b := uint8(v>>11), uint8(v>>5&63), uint8(v&31)
	return color.NRGBA{r<<3 | r>>2, g<<2 | g>>4, b<<3 | b>>2, 255}
}
func mix(a, b color.NRGBA, x, y int) color.NRGBA {
	return color.NRGBA{uint8((int(a.R)*x + int(b.R)*y) / (x + y)), uint8((int(a.G)*x + int(b.G)*y) / (x + y)), uint8((int(a.B)*x + int(b.B)*y) / (x + y)), 255}
}
func decodeBC(p []byte, kind int) [16]color.NRGBA {
	var out [16]color.NRGBA
	var a [16]byte
	for i := range a {
		a[i] = 255
	}
	if kind == 2 {
		for i := range a {
			a[i] = ((p[i/2] >> uint(i%2*4)) & 15) * 17
		}
		p = p[8:]
	} else if kind == 3 {
		var pal [8]byte
		pal[0], pal[1] = p[0], p[1]
		if pal[0] > pal[1] {
			for i := 2; i < 8; i++ {
				pal[i] = byte(((8-i)*int(pal[0]) + (i-1)*int(pal[1])) / 7)
			}
		} else {
			for i := 2; i < 6; i++ {
				pal[i] = byte(((6-i)*int(pal[0]) + (i-1)*int(pal[1])) / 5)
			}
			pal[7] = 255
		}
		var bits uint64
		for i := 0; i < 6; i++ {
			bits |= uint64(p[2+i]) << uint(8*i)
		}
		for i := range a {
			a[i] = pal[(bits>>uint(3*i))&7]
		}
		p = p[8:]
	}
	c0, c1 := le.Uint16(p), le.Uint16(p[2:])
	pal := [4]color.NRGBA{rgb565(c0), rgb565(c1)}
	if kind != 1 || c0 > c1 {
		pal[2] = mix(pal[0], pal[1], 2, 1)
		pal[3] = mix(pal[0], pal[1], 1, 2)
	} else {
		pal[2] = mix(pal[0], pal[1], 1, 1)
	}
	bits := le.Uint32(p[4:])
	for i := range out {
		out[i] = pal[(bits>>uint(2*i))&3]
		if out[i].A != 0 {
			out[i].A = a[i]
		}
	}
	return out
}
func decodeDDSTile(b []byte, r image.Rectangle) (*image.NRGBA, error) {
	if len(b) < 128 || string(b[:4]) != "DDS " || le.Uint32(b[4:]) != 124 {
		return nil, fmt.Errorf("invalid DDS")
	}
	w, h := int(le.Uint32(b[16:])), int(le.Uint32(b[12:]))
	if w <= 0 || h <= 0 || w > 16384 || h > 16384 || !r.In(image.Rect(0, 0, w, h)) || r.Empty() || r.Dx() > 1024 || r.Dy() > 1024 {
		return nil, fmt.Errorf("invalid DDS tile bounds")
	}
	kind, off := 0, 128
	switch string(b[84:88]) {
	case "DXT1":
		kind = 1
	case "DXT3":
		kind = 2
	case "DXT5":
		kind = 3
	case "DX10":
		if len(b) < 148 {
			return nil, fmt.Errorf("short DX10 header")
		}
		off = 148
		switch le.Uint32(b[128:]) {
		case 71, 72:
			kind = 1
		case 74, 75:
			kind = 2
		case 77, 78:
			kind = 3
		case 98, 99:
			kind = 7
		}
	}
	if kind == 0 {
		if len(b) >= 148 && string(b[84:88]) == "DX10" {
			return nil, fmt.Errorf("unsupported DDS DXGI format %d", le.Uint32(b[128:]))
		}
		return nil, fmt.Errorf("unsupported DDS compression %q", string(b[84:88]))
	}
	bs := 16
	if kind == 1 {
		bs = 8
	}
	stride := (w + 3) / 4
	if int64(off)+int64(stride)*int64((h+3)/4)*int64(bs) > int64(len(b)) {
		return nil, fmt.Errorf("truncated DDS blocks")
	}
	img := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	for by := r.Min.Y / 4; by <= (r.Max.Y-1)/4; by++ {
		for bx := r.Min.X / 4; bx <= (r.Max.X-1)/4; bx++ {
			pos := off + (by*stride+bx)*bs
			var px [16]color.NRGBA
			if kind == 7 {
				px = decodeBC7(b[pos : pos+bs])
			} else {
				px = decodeBC(b[pos:pos+bs], kind)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					p := image.Pt(bx*4+x, by*4+y)
					if p.In(r) {
						img.SetNRGBA(p.X-r.Min.X, p.Y-r.Min.Y, px[y*4+x])
					}
				}
			}
		}
	}
	return img, nil
}
