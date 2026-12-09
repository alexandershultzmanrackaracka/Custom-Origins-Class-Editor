package main

import (
	"archive/zip"
	"bufio"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Never extract arbitrary ZIP paths or execute any archive content. Only a
// fixed set of resources is copied under canonical names into a private temp folder.
func resourceKey(name string) string {
	n := strings.ToLower(strings.ReplaceAll(name, "\\", "/"))
	if strings.HasPrefix(n, "/") || strings.Contains(n, ":") {
		return ""
	}
	parts := strings.Split(n, "/")
	for _, p := range parts {
		if p == ".." {
			return ""
		}
	}
	base := path.Base(n)
	if base == "regulation.bin" {
		return base
	}
	for _, stem := range messageStems {
		if base == stem+".msgbnd.dcx" || base == stem+".msgbnd" {
			for i, p := range parts {
				if p == "msg" && i+1 < len(parts)-1 && parts[i+1] != "engus" {
					return ""
				}
			}
			return "msg/engus/" + base
		}
	}
	if base == "01_common.tpf.dcx" || base == "01_common.sblytbnd.dcx" {
		quality := "hi"
		for i, p := range parts {
			if p == "menu" && i+1 < len(parts)-1 {
				if parts[i+1] != "hi" && parts[i+1] != "lo" {
					return ""
				}
				quality = parts[i+1]
			}
		}
		return "menu/" + quality + "/" + base
	}
	return ""
}
func stageZIP(zipPath, root string, log io.Writer) (map[string]bool, error) {
	z, e := zip.OpenReader(zipPath)
	if e != nil {
		return nil, e
	}
	defer z.Close()
	found := map[string]*zip.File{}
	var total uint64
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		key := resourceKey(f.Name)
		if key == "" {
			continue
		}
		if !f.Mode().IsRegular() {
			return nil, fmt.Errorf("nonregular ZIP resource: %s", f.Name)
		}
		if found[key] != nil {
			return nil, fmt.Errorf("ambiguous resource %s: %s and %s; supply a single game data set", key, found[key].Name, f.Name)
		}
		if f.UncompressedSize64 == 0 || f.UncompressedSize64 > maxSize {
			return nil, fmt.Errorf("invalid resource size: %s", f.Name)
		}
		total += f.UncompressedSize64
		if total > 1024*1024*1024 {
			return nil, fmt.Errorf("selected ZIP resources exceed 1 GiB")
		}
		found[key] = f
	}
	if found["regulation.bin"] == nil {
		return nil, fmt.Errorf("ZIP must contain regulation.bin")
	}
	// A compressed and an uncompressed version of the same binder is ambiguous.
	for _, stem := range messageStems {
		k := "msg/engus/" + stem + ".msgbnd"
		if found[k] != nil && found[k+".dcx"] != nil {
			return nil, fmt.Errorf("two versions of %s", k)
		}
	}
	selected := map[string]bool{}
	for key, f := range found {
		dest := filepath.Join(root, filepath.FromSlash(key))
		if e = os.MkdirAll(filepath.Dir(dest), 0700); e != nil {
			return nil, e
		}
		r, e := f.Open()
		if e != nil {
			return nil, e
		}
		w, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			r.Close()
			return nil, e
		}
		n, e := io.Copy(w, io.LimitReader(r, int64(f.UncompressedSize64)+1))
		r.Close()
		ce := w.Close()
		if e != nil {
			return nil, e
		}
		if ce != nil {
			return nil, ce
		}
		if n != int64(f.UncompressedSize64) {
			return nil, fmt.Errorf("ZIP resource size mismatch: %s", f.Name)
		}
		selected[key] = true
		fmt.Fprintf(log, "ZIP: %s -> %s\n", f.Name, key)
	}
	return selected, nil
}
func defaultZIPOutput(z string) string {
	base := strings.TrimSuffix(z, filepath.Ext(z))
	out := base + "_ClassEditor.html"
	for i := 2; ; i++ {
		_, e := os.Stat(out)
		_, le := os.Stat(strings.TrimSuffix(out, filepath.Ext(out)) + ".log")
		if os.IsNotExist(e) && os.IsNotExist(le) {
			return out
		}
		if e != nil && !os.IsNotExist(e) || le != nil && !os.IsNotExist(le) {
			return out
		}
		out = fmt.Sprintf("%s_ClassEditor_%d.html", base, i)
	}
}
func droppedZIP(z string) error {
	fmt.Println("Custom Origins — ZIP catalog builder v1.5.5")
	fmt.Println("Drop a ZIP containing the regulation and game resources. No archive DLLs are loaded.")
	fmt.Println("Enter your trusted Elden Ring Game folder for Oodle and missing vanilla message/icon resources (or press Enter to try ZIP only).")
	fmt.Print("Game folder: ")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	game := strings.Trim(strings.TrimSpace(line), "\"")
	return buildZIPLogged(z, game, "", "")
}
func buildZIPLogged(z, game, editor, out string) error {
	if out == "" {
		out = defaultZIPOutput(z)
	}
	logPath := strings.TrimSuffix(out, filepath.Ext(out)) + ".log"
	f, e := os.OpenFile(logPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if e != nil {
		return e
	}
	defer f.Close()
	log := io.MultiWriter(os.Stdout, f)
	e = buildZIP(z, game, editor, out, log)
	if e != nil {
		fmt.Fprintln(log, "ERROR:", e)
	} else {
		fmt.Fprintln(log, "Generated:", out)
	}
	fmt.Println("Log:", logPath)
	return e
}
func buildZIP(z, game, editor, out string, log io.Writer) error {
	root, e := os.MkdirTemp("", "origins-catalog-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(root)
	selected, e := stageZIP(z, root, log)
	if e != nil {
		return e
	}
	var fallback gameFiles
	setOodle("")
	if game != "" {
		fallback, e = discoverGame(game)
		if e != nil {
			return e
		}
		setOodle(fallback.Oodle)
		fmt.Fprintln(log, "Local fallback resources:", fallback.Root, "(Oodle found:", fallback.Oodle != "", ")")
	}
	f, e := discoverGame(root)
	if e != nil {
		return e
	}
	b, e := readFile(f.Regulation)
	if e != nil {
		return e
	}
	p := payload{Format: 1, Hash: fmt.Sprintf("%x", sha256.Sum256(b)), Status: "zip-game-files", SourceName: filepath.Base(z), Icons: map[string]string{}}
	fmt.Fprintln(log, "Regulation SHA256:", p.Hash, "(ZIP regulation is authoritative)")
	items, e := regulation(f.Regulation)
	if e != nil {
		return e
	}
	names := Names{}
	missing := map[string]bool{}
	for _, s := range messageStems {
		k := "msg/engus/" + s + ".msgbnd"
		if !selected[k] && !selected[k+".dcx"] {
			missing[s] = true
		}
	}
	// Fill only absent binders. Read fallback names first so supplied ZIP names win.
	var packed map[string]packedMessage
	if fallback.Packed {
		var want []string
		for _, s := range messageStems {
			if missing[s] {
				want = append(want, s)
			}
		}
		if len(want) > 0 {
			var errs []string
			packed, errs = packedMessages(fallback.Root, want)
			for _, w := range errs {
				fmt.Fprintln(log, "Fallback warning:", w)
			}
		}
	}
	for _, s := range messageStems {
		if !missing[s] {
			continue
		}
		var m Names
		var er error
		var src string
		for _, q := range fallback.Messages {
			if strings.TrimSuffix(strings.TrimSuffix(filepath.Base(q), ".dcx"), ".msgbnd") == s {
				src = q
				break
			}
		}
		if src != "" {
			m, er = loadNames(src)
		} else if q, ok := packed[s]; ok {
			src = q.source
			m, er = loadNamesBytes(q.data, src)
		}
		if er != nil {
			fmt.Fprintln(log, "Fallback name warning:", src, er)
			continue
		}
		if src == "" {
			fmt.Fprintln(log, "Missing message binder:", s)
			continue
		}
		mergeNames(names, m)
		p.Sources = append(p.Sources, "Local fallback: "+s)
		fmt.Fprintln(log, "Local fallback names:", s)
	}
	for _, q := range f.Messages {
		m, er := loadNames(q)
		if er != nil {
			return fmt.Errorf("ZIP message %s: %w", filepath.Base(q), er)
		}
		mergeNames(names, m)
		p.Sources = append(p.Sources, "ZIP: "+filepath.Base(q))
		fmt.Fprintln(log, "ZIP names:", filepath.Base(q))
	}
	applyNames(items, names)
	p.Rows = exportRows(items)
	for _, r := range p.Rows {
		if r.Name != "" {
			p.Named++
		}
		if r.InternalName {
			p.InternalNames++
		}
	}
	if p.Named == 0 {
		return fmt.Errorf("no named items recovered; supply item message binders and the trusted game folder for Oodle if required")
	}
	unclassified := 0
	for _, v := range items {
		if (v.Category == "Weapon" || v.Category == "Armor" || v.Category == "Goods") && !v.Classified {
			unclassified++
		}
	}
	fmt.Fprintf(log, "Rows: %d; named: %d; placeholders: %d; unclassified: %d\n", len(p.Rows), p.Named, p.InternalNames, unclassified)
	// Never silently combine an atlas with a layout from another source. If a ZIP
	// supplies any icon file it is authoritative, even if incomplete.
	iconsRoot := root
	hasZIPIcons := false
	for k := range selected {
		if strings.HasPrefix(k, "menu/") {
			hasZIPIcons = true
		}
	}
	if !hasZIPIcons && fallback.Root != "" {
		iconsRoot = fallback.Root
		p.Sources = append(p.Sources, "Local fallback: icon atlas and layout")
		fmt.Fprintln(log, "Using local fallback icon atlas and layout; mod-specific icons may be missing or different.")
	} else if hasZIPIcons {
		p.Sources = append(p.Sources, "ZIP: icon resources")
	}
	collectIcons(iconsRoot, &p)
	fmt.Fprintf(log, "Decoded icons: %d; missing: %d\n", len(p.Icons), p.MissingIcons)
	for _, w := range p.IconWarnings {
		fmt.Fprintln(log, "Icon warning:", w)
	}
	return writeCatalog(p, editor, out)
}
