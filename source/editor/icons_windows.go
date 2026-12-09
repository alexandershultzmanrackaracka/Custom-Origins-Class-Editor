package main

import (
	"fmt"
	"image"
	"image/color"
	"unsafe"
)

var iconRoot string
var icons *iconLibrary
var iconAttempt bool
var iconErr error
var iconItemErr error
var dbIcon, edIcon, dbIconText, edIconText uintptr
var dbBitmap, edBitmap uintptr

func resetIcons(root string) {
	iconRoot = root
	icons = nil
	iconAttempt = false
	iconErr = nil
	iconItemErr = nil
	clearPortrait(false)
	clearPortrait(true)
}
func clearPortrait(editor bool) {
	h, b, t := dbIcon, &dbBitmap, dbIconText
	if editor {
		h, b, t = edIcon, &edBitmap, edIconText
	}
	if h == 0 {
		return
	}
	send(h, 0x172, 0, 0)
	if *b != 0 {
		call(g, "DeleteObject", *b)
		*b = 0
	}
	if t != 0 {
		set(t, "Select an item")
	}
}
func showPortrait(v Item, editor bool) {
	iconItemErr = nil
	clearPortrait(editor)
	h, b, t := dbIcon, &dbBitmap, dbIconText
	if editor {
		h, b, t = edIcon, &edBitmap, edIconText
	}
	if h == 0 {
		return
	}
	if v.IconID == 0 || v.IconID == 65535 {
		set(t, "No icon ID")
		return
	}
	if iconRoot == "" {
		set(t, "Select game folder")
		return
	}
	if !iconAttempt {
		iconAttempt = true
		set(t, "Loading icons...")
		call(u, "UpdateWindow", t)
		icons, iconErr = loadIconLibrary(iconRoot)
	}
	if iconErr != nil {
		set(t, "Icons unavailable")
		return
	}
	img, e := icons.get(v.IconID)
	if e != nil {
		iconItemErr = e
		set(t, fmt.Sprintf("Icon %d unavailable", v.IconID))
		return
	}
	*b = makePortraitBitmap(img)
	if *b == 0 {
		set(t, "Image unavailable")
		return
	}
	send(h, 0x172, 0, *b)
	set(t, fmt.Sprintf("Icon %05d", v.IconID))
}
func iconReport() {
	if iconErr != nil {
		errorBox(iconErr)
		return
	}
	if iconItemErr != nil {
		errorBox(iconItemErr)
		return
	}
	if icons != nil {
		info(fmt.Sprintf("%d icon tiles indexed from your game files. Only selected icons are decoded.", len(icons.tiles)))
		return
	}
	info("Select the game folder, then select an item to load its icon. No files are written.")
}

// Render to a 96x96 top-down DIB; blend transparency against a dark neutral backing.
func makePortraitBitmap(src *image.NRGBA) uintptr {
	const size = 96
	type bi struct {
		Size                        uint32
		Width, Height               int32
		Planes, BitCount            uint16
		Compression, SizeImage      uint32
		XPels, YPels                int32
		ColorsUsed, ColorsImportant uint32
	}
	hdr := bi{Size: 40, Width: size, Height: -size, Planes: 1, BitCount: 32}
	var pixels uintptr
	b := call(g, "CreateDIBSection", 0, uintptr(unsafe.Pointer(&hdr)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if b == 0 || pixels == 0 {
		if b != 0 {
			call(g, "DeleteObject", b)
		}
		return 0
	}
	p := unsafe.Slice((*byte)(unsafe.Pointer(pixels)), size*size*4)
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := size, size
	if w > h {
		dh = max(1, h*size/w)
	} else {
		dw = max(1, w*size/h)
	}
	ox, oy := (size-dw)/2, (size-dh)/2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			c := color.NRGBA{35, 35, 35, 255}
			if x >= ox && x < ox+dw && y >= oy && y < oy+dh {
				c = src.NRGBAAt((x-ox)*w/dw, (y-oy)*h/dh)
			}
			a := int(c.A)
			i := (y*size + x) * 4
			p[i] = byte((int(c.B)*a + 35*(255-a)) / 255)
			p[i+1] = byte((int(c.G)*a + 35*(255-a)) / 255)
			p[i+2] = byte((int(c.R)*a + 35*(255-a)) / 255)
			p[i+3] = 0
		}
	}
	return b
}
