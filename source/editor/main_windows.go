package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var k = syscall.NewLazyDLL("kernel32.dll")
var c = syscall.NewLazyDLL("comdlg32.dll")
var g = syscall.NewLazyDLL("gdi32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var ole = syscall.NewLazyDLL("ole32.dll")

func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(a...)
	return r
}

var textRing [128][]uint16
var textPos int

func ptr(s string) uintptr {
	p := syscall.StringToUTF16(strings.ReplaceAll(s, "\x00", ""))
	textPos = (textPos + 1) % len(textRing)
	textRing[textPos] = p
	return uintptr(unsafe.Pointer(&p[0]))
}
func send(h uintptr, m uint32, w, l uintptr) uintptr {
	return call(u, "SendMessageW", h, uintptr(m), w, l)
}
func set(h uintptr, s string) { call(u, "SetWindowTextW", h, ptr(s)) }
func get(h uintptr) string {
	n := call(u, "GetWindowTextLengthW", h)
	b := make([]uint16, n+1)
	call(u, "GetWindowTextW", h, uintptr(unsafe.Pointer(&b[0])), n+1)
	return syscall.UTF16ToString(b)
}

var hwnd, searchBox, category, list, details, status, onlyNamed, folderLabel uintptr
var items, visible []Item
var names = Names{}
var regPath string
var loaded []string
var categoryNames = []string{"All", "Weapons", "Shields", "Casting tools", "Ranged weapons", "Ammunition", "Armor", "Talismans", "Sorceries", "Incantations", "Magic", "Consumables / tools", "Key items", "Crafting materials", "Upgrade materials", "Spirit ashes", "Crystal tears", "Physick flasks", "Remembrances", "Great runes", "Regenerative materials", "Information items", "Other goods", "Raw goods"}

const WS_CHILD = 0x40000000
const WS_VISIBLE = 0x10000000
const WS_TABSTOP = 0x10000
const WM_COMMAND = 0x111
const LB_ADDSTRING = 0x180
const LB_RESETCONTENT = 0x184
const LB_GETCURSEL = 0x188
const CB_ADDSTRING = 0x143
const CB_SETCURSEL = 0x14e
const CB_GETCURSEL = 0x147
const BM_GETCHECK = 0xf0

var font uintptr

func child(cls, text string, style uint32, x, y, w, h, id int) uintptr {
	r := call(u, "CreateWindowExW", 0, ptr(cls), ptr(text), uintptr(style|WS_CHILD|WS_VISIBLE), uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwnd, uintptr(id), 0, 0)
	send(r, 0x30, font, 1)
	if buildingEditor {
		edControls = append(edControls, r)
	} else {
		dbControls = append(dbControls, r)
	}
	return r
}
func errorBox(e error) {
	call(u, "MessageBoxW", hwnd, ptr(e.Error()), ptr("Custom Origins Creator"), 0x10)
}
func info(s string) { call(u, "MessageBoxW", hwnd, ptr(s), ptr("Custom Origins Creator"), 0x40) }

type openFileName struct {
	Size                                       uint32
	Owner, Instance                            uintptr
	Filter, CustomFilter                       uintptr
	MaxCustomFilter, FilterIndex               uint32
	File                                       uintptr
	MaxFile                                    uint32
	FileTitle                                  uintptr
	MaxFileTitle                               uint32
	InitialDir, Title                          uintptr
	Flags                                      uint32
	FileOffset, FileExtension                  uint16
	DefExt, CustData, Hook, Template, Reserved uintptr
	ReservedInt, FlagsEx                       uint32
}

func choose(title, filter, ext string, save bool) string {
	buf := make([]uint16, 32768)
	f := utf16.Encode([]rune(filter + "\x00"))
	t, _ := syscall.UTF16PtrFromString(title)
	e, _ := syscall.UTF16PtrFromString(ext)
	o := openFileName{Owner: hwnd, Filter: uintptr(unsafe.Pointer(&f[0])), FilterIndex: 1, File: uintptr(unsafe.Pointer(&buf[0])), MaxFile: uint32(len(buf)), Title: uintptr(unsafe.Pointer(t)), DefExt: uintptr(unsafe.Pointer(e)), Flags: 0x800 | 0x80000 | 0x8}
	o.Size = uint32(unsafe.Sizeof(o))
	fn := "GetOpenFileNameW"
	if save {
		fn = "GetSaveFileNameW"
		o.Flags |= 2
	} else {
		o.Flags |= 0x1000
	}
	r := call(c, fn, uintptr(unsafe.Pointer(&o)))
	runtime.KeepAlive(f)
	runtime.KeepAlive(t)
	runtime.KeepAlive(e)
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

// Embedded NULs must survive the common dialog filter; StringToUTF16 appends one trailing NUL.
func filterString(s string) string { return s }
func refresh() {
	if searchBox == 0 || category == 0 || list == 0 || status == 0 {
		return
	}
	cat := int(send(category, CB_GETCURSEL, 0, 0))
	if cat < 0 || cat >= len(categoryNames) {
		cat = 0
	}
	visible = browseItems(items, get(searchBox), categoryNames[cat], send(onlyNamed, BM_GETCHECK, 0, 0) == 1)
	send(list, 0xb, 0, 0)
	send(list, LB_RESETCONTENT, 0, 0)
	for _, v := range visible {
		name := v.Name
		if name == "" {
			name = "[No matching name]"
		}
		send(list, LB_ADDSTRING, 0, ptr(fmt.Sprintf("%-10s   %10d    %s", labelItem(v), v.ID, name)))
	}
	send(list, 0xb, 1, 0)
	call(u, "InvalidateRect", list, 0, 1)
	set(details, "Select an item to see its ID and name source.")
	clearPortrait(false)
	n := 0
	for _, v := range items {
		if v.Name != "" {
			n++
		}
	}
	set(status, fmt.Sprintf("%d rows | %d named | %d shown | %d message archives loaded", len(items), n, len(visible), len(loaded)))
}
func selected() (Item, bool) {
	i := int(send(list, LB_GETCURSEL, 0, 0))
	if i < 0 || i >= len(visible) {
		return Item{}, false
	}
	return visible[i], true
}
func copyText(s string) {
	if call(u, "OpenClipboard", hwnd) == 0 {
		errorBox(fmt.Errorf("clipboard unavailable"))
		return
	}
	defer call(u, "CloseClipboard")
	a := syscall.StringToUTF16(s)
	h := call(k, "GlobalAlloc", 2, uintptr(len(a)*2))
	if h == 0 {
		return
	}
	p := call(k, "GlobalLock", h)
	if p == 0 {
		call(k, "GlobalFree", h)
		return
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(a)), a)
	call(k, "GlobalUnlock", h)
	call(u, "EmptyClipboard")
	if call(u, "SetClipboardData", 13, h) == 0 {
		call(k, "GlobalFree", h)
	}
}

// SHBrowseForFolder returns a shell PIDL, not a path. Use the filesystem-only
// dialog and release the PIDL with the COM allocator on every successful pick.
type browseInfo struct {
	Owner, Root, DisplayName, Title uintptr
	Flags                           uint32
	Callback, Param                 uintptr
	Image                           int32
}

func chooseFolder() string { return chooseFolderTitle("Select ELDEN RING or its Game directory") }
func chooseFolderTitle(prompt string) string {
	hr := int32(call(ole, "CoInitializeEx", 0, 2))
	if hr < 0 {
		errorBox(fmt.Errorf("Folder picker initialization failed: 0x%08x", uint32(hr)))
		return ""
	}
	defer call(ole, "CoUninitialize")
	display := make([]uint16, 260)
	title := syscall.StringToUTF16(prompt)
	b := browseInfo{Owner: hwnd, DisplayName: uintptr(unsafe.Pointer(&display[0])), Title: uintptr(unsafe.Pointer(&title[0])), Flags: 0x0001 | 0x0040 | 0x0200}
	pidl := call(shell, "SHBrowseForFolderW", uintptr(unsafe.Pointer(&b)))
	runtime.KeepAlive(display)
	runtime.KeepAlive(title)
	if pidl == 0 {
		return ""
	}
	defer call(ole, "CoTaskMemFree", pidl)
	path := make([]uint16, 32768)
	if call(shell, "SHGetPathFromIDListW", pidl, uintptr(unsafe.Pointer(&path[0]))) == 0 {
		errorBox(fmt.Errorf("Selected folder is not a filesystem directory"))
		return ""
	}
	return syscall.UTF16ToString(path)
}
func openGameFolder() {
	p := chooseFolder()
	if p == "" {
		return
	}
	f, e := discoverGame(p)
	if e != nil {
		errorBox(e)
		return
	}
	set(status, "Reading discovered game files...")
	call(u, "UpdateWindow", status)
	oldOodle := oodlePath
	oodlePath = f.Oodle
	d, e := readGameFiles(f)
	if e != nil {
		oodlePath = oldOodle
		errorBox(e)
		refresh()
		return
	}
	items, names, loaded, regPath = d.Items, d.Names, d.Loaded, f.Regulation
	resetIcons(f.Root)
	if len(loaded) > 0 {
		send(onlyNamed, 0xf1, 1, 0)
		send(edNamed, 0xf1, 1, 0)
	}
	set(folderLabel, "Game folder: "+f.Root)
	set(hwnd, "Custom Origins Creator 0.10.1 - Item Database")
	refresh()
	info(discoverySummary(f, d))
}
func openReg() {
	p := choose("Select Elden Ring regulation", "Regulation (*.bin)\x00*.bin\x00All files\x00*.*\x00", "bin", false)
	if p == "" {
		return
	}
	set(status, "Reading regulation...")
	a, e := regulation(p)
	if e != nil {
		errorBox(e)
		refresh()
		return
	}
	items = a
	regPath = p
	applyNames(items, names)
	refresh()
	set(hwnd, "Custom Origins Creator 0.10.1 - "+filepath.Base(p))
}
func openOodle() {
	p := choose("Select Oodle DLL from your Elden Ring Game directory", "Oodle DLL\x00oo2core_6_win64.dll\x00DLL files\x00*.dll\x00", "dll", false)
	if p == "" {
		return
	}
	if !strings.EqualFold(filepath.Base(p), "oo2core_6_win64.dll") {
		errorBox(fmt.Errorf("Select the game's oo2core_6_win64.dll"))
		return
	}
	oodlePath = p
	set(status, "Oodle library selected: "+p)
}
func openMessage() {
	p := choose("Select item message archive (base, DLC01, then DLC02)", "Message binders\x00*.dcx;*.msgbnd\x00All files\x00*.*\x00", "dcx", false)
	if p == "" {
		return
	}
	set(status, "Reading message archive...")
	m, e := loadNames(p)
	if e != nil {
		errorBox(e)
		refresh()
		return
	}
	mergeNames(names, m)
	loaded = append(loaded, p)
	applyNames(items, names)
	send(onlyNamed, 0xf1, 1, 0)
	send(edNamed, 0xf1, 1, 0)
	refresh()
}
func exportCSV() {
	if len(items) == 0 {
		info("Load a regulation first.")
		return
	}
	p := choose("Save item database", "CSV file\x00*.csv\x00", "csv", true)
	if p == "" {
		return
	}
	if samePath(p, regPath) || samePath(p, oodlePath) {
		errorBox(fmt.Errorf("Refusing to overwrite input"))
		return
	}
	for _, a := range loaded {
		if samePath(p, a) {
			errorBox(fmt.Errorf("Refusing to overwrite input"))
			return
		}
	}
	if !strings.EqualFold(filepath.Ext(p), ".csv") {
		errorBox(fmt.Errorf("Output must have a .csv extension"))
		return
	}
	f, e := os.Create(p)
	if e != nil {
		errorBox(e)
		return
	}
	f.Write([]byte{0xef, 0xbb, 0xbf})
	w := csv.NewWriter(f)
	w.Write([]string{"Category", "ID", "Name", "NameSource", "Group", "Subtype", "QuickEquip"})
	for _, v := range items {
		w.Write([]string{v.Category, fmt.Sprint(v.ID), v.Name, v.NameSource, displayGroup(v), labelItem(v), fmt.Sprint(v.QuickEquip)})
	}
	w.Flush()
	e = w.Error()
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		errorBox(e)
	} else {
		info(fmt.Sprintf("Exported %d rows to %s", len(items), p))
	}
}
func samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	x, _ := filepath.Abs(a)
	y, _ := filepath.Abs(b)
	return strings.EqualFold(x, y)
}
func proc(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x10:
		if !mayDiscard() {
			return 0
		}
		call(u, "DestroyWindow", h)
		return 0
	case 2:
		clearPortrait(false)
		clearPortrait(true)
		call(u, "PostQuitMessage", 0)
		return 0
	case WM_COMMAND:
		id := int(w & 0xffff)
		code := w >> 16
		if editorCommand(id, code) {
			return 0
		}
		switch id {
		case 113:
			iconReport()
		case 111:
			openGameFolder()
		case 101:
			openReg()
		case 102:
			openOodle()
		case 103:
			openMessage()
		case 104:
			if v, ok := selected(); ok {
				copyText(fmt.Sprint(v.ID))
			}
		case 105:
			exportCSV()
		case 106:
			if code == 0x300 {
				refresh()
			}
		case 107:
			if code == 1 {
				refresh()
			}
		case 108:
			if code == 1 || code == 2 {
				if v, ok := selected(); ok {
					set(details, fmt.Sprintf("%s  |  ID %d\r\n%s\r\n%s", labelItem(v), v.ID, v.Name, databaseEquipmentText(v)))
					showPortrait(v, false)
					if code == 2 {
						copyText(fmt.Sprint(v.ID))
					}
				}
			}
		case 109:
			refresh()
		case 110:
			names = Names{}
			loaded = nil
			applyNames(items, names)
			refresh()
		}
		return 0
	}
	return call(u, "DefWindowProcW", h, m, w, l)
}

type wc struct {
	Size, Style                                                uint32
	Proc                                                       uintptr
	ClsExtra, WndExtra                                         int32
	Instance, Icon, Cursor, Background, Menu, Class, IconSmall uintptr
}
type msg struct {
	Hwnd    uintptr
	Message uint32
	W, L    uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}

func main() {
	runtime.LockOSThread()
	inst := call(k, "GetModuleHandleW", 0)
	cn, _ := syscall.UTF16PtrFromString("OriginsCreatorWindow")
	w := wc{Style: 3, Proc: syscall.NewCallback(proc), Instance: inst, Cursor: call(u, "LoadCursorW", 0, 32512), Background: 6, Class: uintptr(unsafe.Pointer(cn))}
	w.Size = uint32(unsafe.Sizeof(w))
	if call(u, "RegisterClassExW", uintptr(unsafe.Pointer(&w))) == 0 {
		return
	}
	hwnd = call(u, "CreateWindowExW", 0, w.Class, ptr("Custom Origins Creator 0.10.1 - Item Database"), 0x00ca0000, 0x80000000, 0x80000000, 960, 735, 0, 0, inst, 0)
	if hwnd == 0 {
		return
	}
	font = call(g, "GetStockObject", 17)
	child("STATIC", "CUSTOM ORIGINS CREATOR  /  ITEM DATABASE", 0, 20, 16, 900, 25, 0)
	child("BUTTON", "Open class editor", WS_TABSTOP, 720, 10, 193, 32, 112)
	folderLabel = child("STATIC", "Select game folder to detect files automatically. Manual overrides are available.", 0, 20, 45, 910, 25, 0)
	child("BUTTON", "Select game folder...", WS_TABSTOP, 20, 77, 175, 32, 111)
	child("BUTTON", "Open regulation...", WS_TABSTOP, 205, 77, 135, 32, 101)
	child("BUTTON", "Select Oodle DLL...", WS_TABSTOP, 350, 77, 133, 32, 102)
	child("BUTTON", "Add item messages...", WS_TABSTOP, 493, 77, 165, 32, 103)
	child("BUTTON", "Clear names", WS_TABSTOP, 668, 77, 102, 32, 110)
	child("BUTTON", "Export CSV...", WS_TABSTOP, 780, 77, 133, 32, 105)
	child("STATIC", "Search name or ID", 0, 20, 128, 155, 22, 0)
	searchBox = child("EDIT", "", WS_TABSTOP|0x800000|0x80, 178, 122, 285, 29, 106)
	category = child("COMBOBOX", "", WS_TABSTOP|3|0x200000, 475, 122, 220, 350, 107)
	for _, v := range categoryNames {
		send(category, CB_ADDSTRING, 0, ptr(v))
	}
	send(category, CB_SETCURSEL, 0, 0)
	onlyNamed = child("BUTTON", "Named only", WS_TABSTOP|3, 704, 122, 160, 29, 109)
	list = child("LISTBOX", "", WS_TABSTOP|0x800000|0x200000|1|0x100, 20, 165, 753, 396, 108)
	dbIcon = child("STATIC", "", 0x0e|0x40, 798, 180, 96, 96, 0)
	dbIconText = child("STATIC", "Select an item", 1, 780, 282, 133, 38, 0)
	child("BUTTON", "Icon status", WS_TABSTOP, 780, 325, 133, 30, 113)
	details = child("STATIC", "Select an item to see its ID and name source.", 0, 20, 572, 730, 65, 0)
	child("BUTTON", "Copy selected ID", WS_TABSTOP, 753, 575, 160, 35, 104)
	status = child("STATIC", "Select game folder to begin. Files are read-only; no game files are modified.", 0, 20, 645, 893, 30, 0)
	createEditor()
	if exe, e := os.Executable(); e == nil {
		p := filepath.Join(filepath.Dir(exe), "CustomOriginsProbe.ini")
		if regularFile(p) {
			importEd(p)
		}
	}
	call(u, "ShowWindow", hwnd, 5)
	call(u, "UpdateWindow", hwnd)
	var v msg
	for {
		r := int32(call(u, "GetMessageW", uintptr(unsafe.Pointer(&v)), 0, 0, 0))
		if r <= 0 {
			break
		}
		call(u, "TranslateMessage", uintptr(unsafe.Pointer(&v)))
		call(u, "DispatchMessageW", uintptr(unsafe.Pointer(&v)))
	}
	runtime.KeepAlive(cn)
}
