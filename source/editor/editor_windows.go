package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var dbControls, edControls []uintptr
var buildingEditor, editorActive bool
var roster []origin
var current = 0
var edRoster, edGroup, edFields, edValue, edLabel, edInfo, edSearch, edItems, edNamed, edStatus uintptr
var edKeys []string
var edResults []Item
var edKey string
var activeINI string
var originalINI []byte
var activeDoc *iniDocument
var savedRoster []origin
var edPath uintptr
var updatingValue bool
var edAffinity, edUpgrade uintptr
var edVariants []Item
var edLevels []int

func resetWeaponControls() {
	edVariants = nil
	edLevels = nil
	if edAffinity != 0 {
		send(edAffinity, 0x14b, 0, 0)
		send(edUpgrade, 0x14b, 0, 0)
		call(u, "EnableWindow", edAffinity, 0)
		call(u, "EnableWindow", edUpgrade, 0)
	}
}
func chooseWeapon(v Item) {
	resetWeaponControls()
	if v.Category != "Weapon" || v.Ammo != "" || (!equippedWeaponKey(edKey) && !inventoryKey(edKey)) {
		return
	}
	edVariants = variantOptions(items, v)
	idx := 0
	for i, x := range edVariants {
		send(edAffinity, CB_ADDSTRING, 0, ptr(affinityLabel(x)))
		if x.ID == v.ID {
			idx = i
		}
	}
	send(edAffinity, CB_SETCURSEL, uintptr(idx), 0)
	call(u, "EnableWindow", edAffinity, 1)
	chooseUpgrade(0)
}
func chooseUpgrade(prefer int) {
	edLevels = nil
	send(edUpgrade, 0x14b, 0, 0)
	i := int(send(edAffinity, CB_GETCURSEL, 0, 0))
	if i < 0 || i >= len(edVariants) {
		call(u, "EnableWindow", edUpgrade, 0)
		return
	}
	edLevels = upgradeOptions(edVariants[i], inventoryKey(edKey))
	idx := 0
	for j, l := range edLevels {
		send(edUpgrade, CB_ADDSTRING, 0, ptr(fmt.Sprintf("+%d", l)))
		if l == prefer {
			idx = j
		}
	}
	send(edUpgrade, CB_SETCURSEL, uintptr(idx), 0)
	call(u, "EnableWindow", edUpgrade, 1)
}

func dirty() bool { return !equalRoster(roster, savedRoster) || pendingValue() }
func pendingValue() bool {
	return edValue != 0 && edKey != "" && current >= 0 && current < len(roster) && get(edValue) != roster[current].Values[edKey]
}
func acceptPending() bool {
	if !pendingValue() {
		return true
	}
	if e := editValue(&roster[current], edKey, get(edValue)); e != nil {
		errorBox(e)
		return false
	}
	updatingValue = true
	set(edValue, roster[current].Values[edKey])
	updatingValue = false
	return true
}
func mayDiscard() bool {
	return !dirty() || call(u, "MessageBoxW", hwnd, ptr("Discard unsaved Origin edits? Choose No to return and save them first."), ptr("Unsaved changes"), 0x34) == 6
}
func importEd(p string) {
	if p == "" {
		return
	}
	if !mayDiscard() {
		return
	}
	b, e := readINIFile(p)
	if e != nil {
		errorBox(e)
		return
	}
	d, r, e := importINI(b)
	if e != nil {
		errorBox(e)
		return
	}
	activeINI = p
	originalINI = b
	activeDoc = d
	roster = r
	savedRoster = cloneRoster(r)
	current = 0
	edKey = ""
	showEditor(true)
}
func openEdINI() { importEd(choose("Open Custom Origins INI", "INI files\x00*.ini\x00", "ini", false)) }
func findEdINI() {
	p := chooseFolderTitle("Select the Custom Origins mod folder or ME3 profile directory")
	if p == "" {
		return
	}
	hits, e := discoverModINI(p)
	if e != nil {
		errorBox(e)
		return
	}
	if len(hits) == 1 {
		importEd(hits[0])
		return
	}
	if len(hits) == 0 {
		info("No CustomOriginsProbe.ini found. Use Open INI to select it manually.")
		return
	}
	info(fmt.Sprintf("Found %d matching INIs. Choose the active file manually to avoid editing a different profile.", len(hits)))
	openEdINI()
}
func itemDisplay(o origin, key, value string) string {
	cat := itemCategory(o, key)
	if cat == "" {
		return value
	}
	if value == "-1" {
		return "(empty)"
	}
	id, e := strconv.Atoi(value)
	if e != nil {
		return value
	}
	if cat == "Weapon" {
		if w, l, ok := encodedWeapon(items, int32(id), equippedWeaponKey(key)); ok && w.Name != "" {
			suffix := ""
			if l > 0 {
				suffix = fmt.Sprintf(" +%d", l)
			}
			return w.Name + suffix + " [" + value + "]"
		}
	}
	for _, i := range items {
		if i.Category == cat && int(i.ID) == id && i.Name != "" {
			return i.Name + " [" + value + "]"
		}
	}
	return value
}
func saveEdINI() {
	if activeINI == "" {
		exportEd(true)
		return
	}
	if !acceptPending() {
		return
	}
	if !dirty() {
		info("No changes to save.")
		return
	}
	s, e := mergedINI(activeDoc, roster, items)
	if e != nil {
		errorBox(e)
		return
	}
	if !confirmIDs() {
		return
	}
	if call(u, "MessageBoxW", hwnd, ptr("Save changes to:\r\n"+activeINI+"\r\n\r\nA timestamped backup will be created first. Keep Elden Ring closed when editing the INI."), ptr("Save Custom Origins INI"), 0x34) != 6 {
		return
	}
	b := iniBytes(s)
	backup, e := saveExistingINI(activeINI, originalINI, b)
	if e != nil {
		errorBox(e)
		return
	}
	originalINI = b
	activeDoc, _, _ = importINI(b)
	savedRoster = cloneRoster(roster)
	refreshRoster()
	refreshFields()
	info("INI saved. Backup:\r\n" + backup)
}
func confirmIDs() bool {
	return len(items) > 0 || call(u, "MessageBoxW", hwnd, ptr("No regulation loaded. Item IDs have not been checked. Continue?"), ptr("Unverified IDs"), 0x34) == 6
}

func edChild(cls, t string, style uint32, x, y, w, h, id int) uintptr {
	return child(cls, t, style, x, y, w, h, id)
}
func showEditor(on bool) {
	editorActive = on
	for _, h := range dbControls {
		v := uintptr(5)
		if on {
			v = 0
		}
		call(u, "ShowWindow", h, v)
	}
	for _, h := range edControls {
		v := uintptr(0)
		if on {
			v = 5
		}
		call(u, "ShowWindow", h, v)
	}
	if on {
		set(hwnd, "Custom Origins Creator 0.10.1 - Class Editor")
		refreshRoster()
		refreshFields()
	} else {
		set(hwnd, "Custom Origins Creator 0.10.1 - Item Database")
		refresh()
	}
}
func refreshRoster() {
	send(edRoster, LB_RESETCONTENT, 0, 0)
	for _, o := range roster {
		send(edRoster, LB_ADDSTRING, 0, ptr(fmt.Sprintf("%02d  %s", o.ID, o.Values["Name"])))
	}
	if current >= len(roster) {
		current = len(roster) - 1
	}
	if current < 0 {
		current = 0
	}
	send(edRoster, 0x186, uintptr(current), 0)
	updateEdStatus()
}
func updateEdStatus() {
	if len(roster) == 0 {
		return
	}
	o := roster[current]
	l, _ := level(o)
	s := fmt.Sprintf("%d / 32 Origins  |  ID %d  |  Level %d  |  %d database rows", len(roster), o.ID, l, len(items))
	if e := validate(o, items); e != nil {
		s += "  |  " + e.Error()
	}
	if dirty() {
		s = "UNSAVED | " + s
	}
	if len(items) > 0 {
		s += "\r\n" + checkBuild(o, items).summary() + " | " + checkMemory(o, items).summary()
	}
	set(edStatus, s)
	path := activeINI
	if path == "" {
		path = "Bundled templates (no INI open)"
	}
	set(edPath, path)
}
func refreshFields() {
	if len(roster) == 0 {
		return
	}
	g := int(send(edGroup, CB_GETCURSEL, 0, 0))
	if g < 0 || g >= len(groups) {
		g = 0
	}
	edKeys = groupKeys(g)
	send(edFields, LB_RESETCONTENT, 0, 0)
	sel := 0
	for i, k := range edKeys {
		v, ok := roster[current].Values[k]
		if !ok {
			v = "(inherit)"
		} else {
			v = itemDisplay(roster[current], k, v)
		}
		if rr := []rune(v); len(rr) > 40 {
			v = string(rr[:40]) + "..."
		}
		send(edFields, LB_ADDSTRING, 0, ptr(k+" = "+v))
		if k == edKey {
			sel = i
		}
	}
	send(edFields, 0x186, uintptr(sel), 0)
	chooseField()
	updateEdStatus()
}
func chooseField() {
	i := int(send(edFields, LB_GETCURSEL, 0, 0))
	if i < 0 || i >= len(edKeys) {
		return
	}
	edKey = edKeys[i]
	o := roster[current]
	set(edLabel, "Selected field: "+edKey)
	updatingValue = true
	set(edValue, o.Values[edKey])
	updatingValue = false
	hint := "Edit the value, then click Apply. Blank optional numeric fields inherit."
	cat := itemCategory(o, edKey)
	if cat != "" {
		hint = "Compatible items only. Search by name, ID or type. -1 clears. Current: " + itemDisplay(o, edKey, o.Values[edKey])
		if inventoryKey(edKey) {
			hint = "Inventory: type is set automatically. Weapons use exact +0 rows only."
		}
	}
	if equippedWeaponKey(edKey) {
		hint = "Select a weapon, affinity and upgrade, then Assign. Existing IDs are retained until Apply or Assign."
	}
	if edKey == "Level" {
		hint = "Automatically calculated from all eight attributes."
	}
	if strings.HasSuffix(edKey, "Type") {
		hint = "Enter Goods, Weapon, Shield, Armor or Talisman (or 0–3)."
	}
	set(edInfo, hint)
	refreshEditorItems()
}
func refreshEditorItems() {
	if edItems == 0 || len(roster) == 0 {
		return
	}
	cat := itemCategory(roster[current], edKey)
	send(edItems, 0xb, 0, 0)
	send(edItems, LB_RESETCONTENT, 0, 0)
	edResults = nil
	clearPortrait(true)
	resetWeaponControls()
	if cat != "" {
		edResults = slotItems(items, roster[current], edKey, get(edSearch), "All compatible", send(edNamed, BM_GETCHECK, 0, 0) == 1)
		edResults = collapseWeaponFamilies(edResults, get(edSearch), send(edNamed, BM_GETCHECK, 0, 0) == 1)
		for _, i := range edResults {
			n := i.Name
			if n == "" {
				n = "[Unnamed]"
			}
			send(edItems, LB_ADDSTRING, 0, ptr(fmt.Sprintf("%s | %s [%d]", n, labelItem(i), i.ID)))
		}
	}
	send(edItems, 0xb, 1, 0)
	call(u, "InvalidateRect", edItems, 0, 1)
	// Preselect the equipped variant and its existing reinforcement when visible.
	// This is a display operation, not a change to the INI.
	if cat == "Weapon" && (equippedWeaponKey(edKey) || inventoryKey(edKey)) {
		if id, e := strconv.Atoi(roster[current].Values[edKey]); e == nil && id >= 0 {
			if v, l, ok := encodedWeapon(items, int32(id), equippedWeaponKey(edKey)); ok && v.Ammo == "" {
				idx := -1
				for i, x := range edResults {
					if x.Category == "Weapon" && x.ID == v.ID {
						idx = i
						break
					}
					if idx < 0 && v.AffinityFamily && x.Category == "Weapon" && x.AffinityFamily && x.ID == v.WeaponOrigin {
						idx = i
					}
				}
				if idx >= 0 {
					send(edItems, 0x186, uintptr(idx), 0)
					chooseWeapon(v)
					chooseUpgrade(l)
					showEquipmentDetails(v)
				}
			}
		}
	}
}
func applyEd() {
	if len(roster) == 0 || edKey == "" {
		return
	}
	if e := editValue(&roster[current], edKey, get(edValue)); e != nil {
		errorBox(e)
		return
	}
	refreshRoster()
	refreshFields()
}
func useEdItem() {
	i := int(send(edItems, LB_GETCURSEL, 0, 0))
	if i < 0 || i >= len(edResults) {
		return
	}
	if !acceptPending() {
		return
	}
	v := edResults[i]
	if v.Category == "Weapon" && v.Ammo == "" && (equippedWeaponKey(edKey) || inventoryKey(edKey)) {
		if len(edVariants) == 0 {
			chooseWeapon(v)
		}
		a, l := int(send(edAffinity, CB_GETCURSEL, 0, 0)), int(send(edUpgrade, CB_GETCURSEL, 0, 0))
		if a < 0 || a >= len(edVariants) || l < 0 || l >= len(edLevels) {
			errorBox(fmt.Errorf("Select an affinity and reinforcement level"))
			return
		}
		chosen, e := weaponChoice(items, v, edVariants[a], edLevels[l], inventoryKey(edKey))
		if e != nil {
			errorBox(e)
			return
		}
		v = chosen
	}
	if e := assignItem(&roster[current], edKey, v); e != nil {
		errorBox(e)
		return
	}
	refreshRoster()
	refreshFields()
}
func nextID() int {
	used := map[int]bool{}
	for _, o := range roster {
		used[o.ID] = true
	}
	for i := 12; i < 32; i++ {
		if !used[i] {
			return i
		}
	}
	for i := 0; i < 12; i++ {
		if !used[i] {
			return i
		}
	}
	return -1
}
func addEd(duplicate bool) {
	id := nextID()
	if id < 0 {
		info("All 32 IDs are in use.")
		return
	}
	o := newOrigin(id)
	if duplicate {
		for k, v := range roster[current].Values {
			o.Values[k] = v
		}
		n := o.Values["Name"] + " copy"
		if len([]rune(n)) > 63 {
			n = fmt.Sprintf("Copy of Origin %d", roster[current].ID)
		}
		o.Values["Name"] = n
	}
	roster = append(roster, o)
	current = len(roster) - 1
	refreshRoster()
	refreshFields()
}
func moveEd(d int) {
	n := current + d
	if n < 0 || n >= len(roster) {
		return
	}
	if n == 0 && roster[current].ID >= 12 || current == 0 && roster[n].ID >= 12 {
		info("The first slot must retain a native ID (0–11).")
		return
	}
	roster[n], roster[current] = roster[current], roster[n]
	current = n
	refreshRoster()
	refreshFields()
}
func deleteEd() {
	if len(roster) <= 1 || current == 0 && roster[1].ID >= 12 {
		info("Keep a native ID first and at least one Origin.")
		return
	}
	if call(u, "MessageBoxW", hwnd, ptr("Delete this Origin definition? Existing saves using its ID will no longer have the same definition."), ptr("Confirm removal"), 0x34) != 6 {
		return
	}
	roster = append(roster[:current], roster[current+1:]...)
	refreshRoster()
	refreshFields()
}
func exportEd(save bool) {
	if !acceptPending() {
		return
	}
	s, e := mergedINI(activeDoc, roster, items)
	if e != nil {
		errorBox(e)
		return
	}
	if !confirmIDs() {
		return
	}
	if !save {
		copyText(s)
		info("Complete INI copied. Paste into a separate file or back up your current INI first.")
		return
	}
	p := choose("Save generated INI (choose a new file)", "INI file\x00*.ini\x00", "ini", true)
	if p == "" {
		return
	}
	if !strings.EqualFold(filepath.Ext(p), ".ini") {
		errorBox(fmt.Errorf("Output must be .ini"))
		return
	}
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		errorBox(fmt.Errorf("Choose a new filename; existing files are never overwritten: %w", e))
		return
	}
	_, e = f.Write(iniBytes(s))
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		errorBox(e)
	} else {
		activeINI = p
		originalINI = iniBytes(s)
		activeDoc, _, _ = importINI(originalINI)
		savedRoster = cloneRoster(roster)
		refreshRoster()
		refreshFields()
		info("New INI saved. It is now the active editor file.")
	}
}
func editorCommand(id int, code uintptr) bool {
	switch id {
	case 112:
		showEditor(true)
	case 201:
		if acceptPending() {
			showEditor(false)
		}
	case 202:
		if code == 1 {
			n := int(send(edRoster, LB_GETCURSEL, 0, 0))
			if n >= 0 && n < len(roster) {
				if !acceptPending() {
					send(edRoster, 0x186, uintptr(current), 0)
					return true
				}
				current = n
				refreshRoster()
				refreshFields()
			}
		}
	case 203:
		if code == 1 {
			if !acceptPending() {
				send(edGroup, CB_SETCURSEL, uintptr(fieldGroup(edKey)), 0)
				return true
			}
			edKey = ""
			refreshFields()
		}
	case 204:
		if code == 1 {
			n := int(send(edFields, LB_GETCURSEL, 0, 0))
			if !acceptPending() {
				for i, k := range edKeys {
					if k == edKey {
						send(edFields, 0x186, uintptr(i), 0)
					}
				}
				return true
			}
			if n >= 0 && n < len(edKeys) {
				edKey = edKeys[n]
			}
			refreshRoster()
			refreshFields()
		}
	case 205:
		applyEd()
	case 206:
		if code == 0x300 {
			refreshEditorItems()
		}
	case 222:
		iconReport()
	case 207:
		if code == 1 {
			i := int(send(edItems, LB_GETCURSEL, 0, 0))
			if i >= 0 && i < len(edResults) {
				showPortrait(edResults[i], true)
				chooseWeapon(edResults[i])
				showEquipmentDetails(edResults[i])
			}
		}
		if code == 2 {
			useEdItem()
		}
	case 223:
		if code == 1 {
			prefer := 0
			j := int(send(edUpgrade, CB_GETCURSEL, 0, 0))
			if j >= 0 && j < len(edLevels) {
				prefer = edLevels[j]
			}
			chooseUpgrade(prefer)
			i := int(send(edAffinity, CB_GETCURSEL, 0, 0))
			if i >= 0 && i < len(edVariants) {
				showPortrait(edVariants[i], true)
				showEquipmentDetails(edVariants[i])
			}
		}
	case 225:
		if acceptPending() {
			refreshRoster()
			refreshFields()
			if len(items) == 0 {
				info("Load a regulation before checking equipment.")
			} else {
				r := checkBuild(roster[current], items)
				m := checkMemory(roster[current], items)
				info("Active regulation: " + regPath + "\r\n\r\n" + r.summary() + "\r\n" + m.summary() + "\r\n\r\n" + strings.Join(append(r.Lines, m.Lines...), "\r\n") + "\r\n\r\nBase stats from the active regulation; standard roll thresholds and Moon of Nokstella +2 memory assumption. Other passive effects, special equipment mechanics and DLL modifiers are not included. Memory is estimated after inventory grants; warnings do not block export.")
			}
		}
	case 224:
	// Selection is consumed by Assign; never mutate an Origin until requested.
	case 208:
		useEdItem()
	case 209:
		if !acceptPending() {
			return true
		}
		addEd(false)
	case 210:
		if !acceptPending() {
			return true
		}
		addEd(true)
	case 211:
		if !acceptPending() {
			return true
		}
		deleteEd()
	case 212:
		if !acceptPending() {
			return true
		}
		moveEd(-1)
	case 213:
		if !acceptPending() {
			return true
		}
		moveEd(1)
	case 214:
		exportEd(false)
	case 215:
		exportEd(true)
	case 218:
		if code == 0x300 && !updatingValue && !buildingEditor && edStatus != 0 {
			updateEdStatus()
		}
	case 219:
		openEdINI()
	case 220:
		findEdINI()
	case 221:
		saveEdINI()
	case 216:
		refreshEditorItems()
	case 217:
		if !acceptPending() {
			return true
		}
		if e := validate(roster[current], items); e != nil {
			errorBox(e)
		} else {
			copyText(fmt.Sprintf("; In [Origins]: Slot%02d=%d\r\n", current, roster[current].ID) + block(roster[current], current))
			info("Origin block copied. Update its Slot entry when pasting.")
		}
	default:
		return false
	}
	return true
}
func createEditor() {
	buildingEditor = true
	roster = parseDefaults()
	savedRoster = cloneRoster(roster)
	edChild("STATIC", "CUSTOM ORIGINS  /  CLASS EDITOR", 0, 20, 16, 265, 24, 0)
	edChild("BUTTON", "Open INI...", WS_TABSTOP, 290, 10, 120, 30, 219)
	edChild("BUTTON", "Find mod INI...", WS_TABSTOP, 418, 10, 135, 30, 220)
	edChild("BUTTON", "Save changes", WS_TABSTOP, 561, 10, 150, 30, 221)
	edChild("BUTTON", "Item database / files", WS_TABSTOP, 720, 10, 193, 30, 201)
	edPath = edChild("STATIC", "", 0, 20, 41, 893, 18, 0)
	edChild("STATIC", "Origin roster (permanent IDs)", 0, 20, 60, 220, 24, 0)
	edRoster = edChild("LISTBOX", "", WS_TABSTOP|0x800000|0x200000|1|0x100, 20, 87, 222, 345, 202)
	edChild("BUTTON", "New", WS_TABSTOP, 20, 442, 105, 30, 209)
	edChild("BUTTON", "Duplicate", WS_TABSTOP, 132, 442, 110, 30, 210)
	edChild("BUTTON", "Move up", WS_TABSTOP, 20, 478, 105, 30, 212)
	edChild("BUTTON", "Move down", WS_TABSTOP, 132, 478, 110, 30, 213)
	edChild("BUTTON", "Delete Origin", WS_TABSTOP, 20, 514, 222, 30, 211)
	edChild("BUTTON", "Equipment / stat report", WS_TABSTOP, 20, 550, 222, 30, 225)
	edChild("STATIC", "Field group", 0, 255, 60, 320, 24, 0)
	edGroup = edChild("COMBOBOX", "", WS_TABSTOP|3|0x200000, 255, 87, 320, 260, 203)
	for _, s := range groups {
		send(edGroup, CB_ADDSTRING, 0, ptr(s))
	}
	send(edGroup, CB_SETCURSEL, 0, 0)
	edFields = edChild("LISTBOX", "", WS_TABSTOP|0x800000|0x200000|1|0x100, 255, 120, 320, 312, 204)
	edLabel = edChild("STATIC", "Selected field", 0, 255, 442, 320, 22, 0)
	edValue = edChild("EDIT", "", WS_TABSTOP|0x800000|4|0x40|0x200000, 255, 465, 320, 63, 218)
	edChild("BUTTON", "Apply value", WS_TABSTOP, 255, 535, 320, 30, 205)
	edInfo = edChild("STATIC", "", 0, 255, 571, 320, 59, 0)
	edChild("STATIC", "Search matching item names or IDs", 0, 590, 60, 323, 24, 0)
	edSearch = edChild("EDIT", "", WS_TABSTOP|0x800000|0x80, 590, 87, 323, 28, 206)
	edNamed = edChild("BUTTON", "Named only", WS_TABSTOP|3, 590, 120, 323, 26, 216)
	edItems = edChild("LISTBOX", "", WS_TABSTOP|0x800000|0x200000|1|0x100, 590, 152, 323, 202, 207)
	edChild("STATIC", "Affinity", 0, 590, 360, 200, 18, 0)
	edChild("STATIC", "Upgrade", 0, 805, 360, 108, 18, 0)
	edAffinity = edChild("COMBOBOX", "", WS_TABSTOP|3|0x200000, 590, 379, 205, 240, 223)
	edUpgrade = edChild("COMBOBOX", "", WS_TABSTOP|3|0x200000, 805, 379, 108, 240, 224)
	resetWeaponControls()
	edIcon = edChild("STATIC", "", 0x0e|0x40, 600, 420, 96, 96, 0)
	edIconText = edChild("STATIC", "Select an item", 0, 710, 426, 203, 40, 0)
	edChild("BUTTON", "Icon status", WS_TABSTOP, 710, 470, 150, 30, 222)
	edChild("BUTTON", "Assign selected item", WS_TABSTOP, 590, 535, 323, 30, 208)
	edChild("BUTTON", "Copy this Origin", WS_TABSTOP, 20, 591, 222, 30, 217)
	edChild("BUTTON", "Copy full INI", WS_TABSTOP, 590, 575, 155, 38, 214)
	edChild("BUTTON", "Save new INI...", WS_TABSTOP, 752, 575, 161, 38, 215)
	edStatus = edChild("STATIC", "", 0, 20, 640, 893, 42, 0)
	buildingEditor = false
	showEditor(false)
}

func showEquipmentDetails(v Item) {
	if len(roster) == 0 {
		return
	}
	s := itemEquipmentText(roster[current], v)
	if s != "" {
		set(edInfo, s+"\r\nBase stats; passive effects excluded.")
	}
}
