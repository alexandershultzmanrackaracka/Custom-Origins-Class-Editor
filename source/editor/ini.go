package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

const maxINI = 2 * 1024 * 1024

type iniSection struct {
	name   string
	lines  []string
	values map[string]string
}
type iniDocument struct {
	sections    []iniSection
	activeCount int
}

func decodeINI(b []byte) (string, error) {
	if len(b) > maxINI {
		return "", fmt.Errorf("INI exceeds 2 MiB")
	}
	if bytes.HasPrefix(b, []byte{0xff, 0xfe}) {
		b = b[2:]
		if len(b)%2 != 0 {
			return "", fmt.Errorf("Truncated UTF-16 INI")
		}
		v := make([]uint16, len(b)/2)
		for i := range v {
			v[i] = binary.LittleEndian.Uint16(b[i*2:])
		}
		s := string(utf16.Decode(v))
		if !reflect.DeepEqual(utf16.Encode([]rune(s)), v) && len(v) > 0 {
			return "", fmt.Errorf("Invalid UTF-16 text")
		}
		return s, nil
	}
	if bytes.HasPrefix(b, []byte{0xfe, 0xff}) {
		return "", fmt.Errorf("UTF-16 big endian is unsupported; use UTF-16 LE or UTF-8")
	}
	b = bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})
	if !utf8.Valid(b) {
		return "", fmt.Errorf("Unsupported INI encoding; save as UTF-16 LE or UTF-8 first")
	}
	return string(b), nil
}
func readINIFile(p string) ([]byte, error) {
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	s, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !s.Mode().IsRegular() || s.Size() > maxINI {
		return nil, fmt.Errorf("INI must be a regular file under 2 MiB")
	}
	b, e := io.ReadAll(io.LimitReader(f, maxINI+1))
	if len(b) > maxINI {
		return nil, fmt.Errorf("INI exceeds 2 MiB")
	}
	return b, e
}
func iniKV(line string) (string, string, bool) {
	s := strings.TrimSpace(line)
	if s == "" || strings.HasPrefix(s, ";") || strings.HasPrefix(s, "#") {
		return "", "", false
	}
	k, v, ok := strings.Cut(s, "=")
	return strings.TrimSpace(k), strings.TrimSpace(v), ok
}
func profileValue(v string) string {
	if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
		return v[1 : len(v)-1]
	}
	return v
}
func slotNumber(s, prefix string) (int, bool) {
	s = strings.ToLower(s)
	if !strings.HasPrefix(s, prefix) || len(s) != len(prefix)+2 {
		return 0, false
	}
	a := s[len(prefix):]
	if a[0] < '0' || a[0] > '9' || a[1] < '0' || a[1] > '9' {
		return 0, false
	}
	n, _ := strconv.Atoi(a)
	return n, n < 32
}
func importINI(b []byte) (*iniDocument, []origin, error) {
	s, e := decodeINI(b)
	if e != nil {
		return nil, nil, e
	}
	if strings.ContainsRune(s, 0) {
		return nil, nil, fmt.Errorf("Embedded NUL in INI")
	}
	d := &iniDocument{sections: []iniSection{{values: map[string]string{}}}}
	lookup := map[string]int{}
	idx := 0
	for _, line := range strings.Split(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[") {
			if !strings.HasSuffix(t, "]") {
				return nil, nil, fmt.Errorf("Invalid section: %s", t)
			}
			name := strings.TrimSpace(t[1 : len(t)-1])
			key := strings.ToLower(name)
			if name == "" {
				return nil, nil, fmt.Errorf("Empty section")
			}
			if _, ok := lookup[key]; ok {
				return nil, nil, fmt.Errorf("Duplicate section: %s", name)
			}
			idx = len(d.sections)
			lookup[key] = idx
			d.sections = append(d.sections, iniSection{name: name, values: map[string]string{}})
			continue
		}
		sec := &d.sections[idx]
		sec.lines = append(sec.lines, line)
		if k, v, ok := iniKV(line); ok {
			k = strings.ToLower(k)
			if k == "" {
				return nil, nil, fmt.Errorf("Empty key in [%s]", sec.name)
			}
			if _, ok := sec.values[k]; ok {
				return nil, nil, fmt.Errorf("Duplicate key %s in [%s]", k, sec.name)
			}
			sec.values[k] = profileValue(v)
		}
	}
	_, gok := lookup["general"]
	oi, ook := lookup["origins"]
	if !gok || !ook {
		return nil, nil, fmt.Errorf("Expected [General] and [Origins] from Custom Origins v0.30")
	}
	count := 0
	for k := range d.sections[oi].values {
		if strings.HasPrefix(k, "slot") {
			if _, ok := slotNumber(k, "slot"); !ok {
				return nil, nil, fmt.Errorf("Invalid roster key %s", k)
			}
			count++
		}
	}
	if count < 1 || count > 32 {
		return nil, nil, fmt.Errorf("Expected 1–32 roster slots")
	}
	d.activeCount = count
	canon := map[string]string{"name": "Name", "description": "Description"}
	for _, f := range numericFields {
		canon[strings.ToLower(f.Key)] = f.Key
	}
	roster := make([]origin, 0, count)
	seen := map[int]bool{}
	for i := 0; i < count; i++ {
		id, e := number(d.sections[oi].values[fmt.Sprintf("slot%02d", i)], 0, 31)
		if e != nil || seen[id] {
			return nil, nil, fmt.Errorf("Invalid or duplicate permanent ID in Slot%02d", i)
		}
		seen[id] = true
		si, ok := lookup[fmt.Sprintf("origin%02d", i)]
		if !ok {
			return nil, nil, fmt.Errorf("Missing [Origin%02d]", i)
		}
		o := origin{ID: id, Values: map[string]string{}}
		for _, line := range d.sections[si].lines {
			if k, v, ok := iniKV(line); ok {
				if c, ok := canon[strings.ToLower(k)]; ok {
					k = c
					v = profileValue(v)
				}
				o.Values[k] = v
			}
		}
		roster = append(roster, o)
	}
	return d, roster, nil
}
func cloneRoster(r []origin) []origin {
	a := make([]origin, len(r))
	for i, o := range r {
		a[i] = origin{ID: o.ID, Values: map[string]string{}}
		for k, v := range o.Values {
			a[i].Values[k] = v
		}
	}
	return a
}
func equalRoster(a, b []origin) bool { return reflect.DeepEqual(a, b) }
func mergedINI(d *iniDocument, r []origin, db []Item) (string, error) {
	if _, e := generate(r, db); e != nil {
		return "", e
	}
	if d == nil {
		var e error
		d, _, e = importINI([]byte(defaultINI))
		if e != nil {
			return "", e
		}
	}
	var b strings.Builder
	writeLine := func(s string) { b.WriteString(s); b.WriteString("\r\n") }
	for _, sec := range d.sections {
		lower := strings.ToLower(sec.name)
		if n, ok := slotNumber(lower, "origin"); ok {
			if n < d.activeCount {
				continue
			}
			if n < len(r) {
				return "", fmt.Errorf("Inactive [%s] would be overwritten; move or remove it in a backup copy before expanding the roster", sec.name)
			}
		}
		if sec.name != "" {
			writeLine("[" + sec.name + "]")
		}
		for _, line := range sec.lines {
			k, _, ok := iniKV(line)
			if ok && lower == "general" && !strings.EqualFold(k, "SeamlessCompatibility") {
				continue
			}
			if ok && lower == "origins" {
				if n, ok := slotNumber(k, "slot"); ok {
					if n < d.activeCount {
						continue
					}
					if n < len(r) {
						return "", fmt.Errorf("Inactive %s would be overwritten; resolve it in a backup copy first", k)
					}
				}
			}
			writeLine(line)
		}
		if lower == "origins" {
			for i, o := range r {
				writeLine(fmt.Sprintf("Slot%02d=%d", i, o.ID))
			}
			writeLine("")
		}
	}
	known := map[string]bool{"Name": true, "Description": true}
	for _, f := range numericFields {
		known[f.Key] = true
	}
	for i, o := range r {
		writeLine("")
		b.WriteString(block(o, i))
		var extra []string
		for k := range o.Values {
			if !known[k] {
				extra = append(extra, k)
			}
		}
		sort.Strings(extra)
		for _, k := range extra {
			writeLine(k + "=" + o.Values[k])
		}
	}
	return b.String(), nil
}
func discoverModINI(root string) ([]string, error) {
	root, e := filepath.Abs(root)
	if e != nil {
		return nil, e
	}
	var hits []string
	dirs := 0
	e = filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			dirs++
			if dirs > 5000 {
				return fmt.Errorf("Too many folders; select the Custom Origins DLL directory directly")
			}
			rel, _ := filepath.Rel(root, p)
			if rel != "." && len(strings.Split(rel, string(filepath.Separator))) > 5 {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink == 0 && strings.EqualFold(d.Name(), "CustomOriginsProbe.ini") && regularFile(p) {
			hits = append(hits, p)
		}
		return nil
	})
	sort.Strings(hits)
	return hits, e
}
func saveExistingINI(p string, original, newData []byte) (string, error) {
	if !strings.EqualFold(filepath.Ext(p), ".ini") {
		return "", fmt.Errorf("Refusing to overwrite a non-INI file")
	}
	s, e := os.Lstat(p)
	if e != nil {
		return "", e
	}
	if !s.Mode().IsRegular() {
		return "", fmt.Errorf("Refusing to overwrite a non-regular file or symlink")
	}
	check := func() error {
		b, e := readINIFile(p)
		if e != nil {
			return e
		}
		if !bytes.Equal(b, original) {
			return fmt.Errorf("INI changed on disk since import. Reopen it before saving.")
		}
		return nil
	}
	if e = check(); e != nil {
		return "", e
	}
	backup := p + "." + time.Now().Format("20060102-150405.000000000") + ".bak"
	f, e := os.OpenFile(backup, os.O_CREATE|os.O_EXCL|os.O_WRONLY, s.Mode().Perm())
	if e != nil {
		return "", e
	}
	_, e = f.Write(original)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(backup)
		return "", fmt.Errorf("Backup failed; original untouched: %w", e)
	}
	temp, e := os.CreateTemp(filepath.Dir(p), ".origins-*.tmp")
	if e != nil {
		return backup, e
	}
	defer os.Remove(temp.Name())
	_, e = temp.Write(newData)
	if e == nil {
		e = temp.Sync()
	}
	ce = temp.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return backup, e
	}
	if e = check(); e != nil {
		return backup, e
	}
	if e = replaceINI(temp.Name(), p); e != nil {
		return backup, fmt.Errorf("Replacement failed; backup at %s: %w", backup, e)
	}
	return backup, nil
}
