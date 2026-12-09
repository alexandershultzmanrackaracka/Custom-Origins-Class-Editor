package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type gameFiles struct {
	Root, Regulation, Oodle string
	Messages                []string
	Missing                 []string
	Packed                  bool
}

func regularFile(p string) bool { s, e := os.Stat(p); return e == nil && s.Mode().IsRegular() }
func discoverGame(selected string) (gameFiles, error) {
	var f gameFiles
	root, e := filepath.Abs(selected)
	if e != nil {
		return f, e
	}
	// Support either the install root or its actual Game directory. Never search
	// recursively, so an old backup/mod cannot silently replace game resources.
	for _, p := range []string{root, filepath.Join(root, "Game")} {
		r := filepath.Join(p, "regulation.bin")
		if regularFile(r) {
			f.Root = p
			f.Regulation = r
			break
		}
	}
	if f.Root == "" {
		return f, fmt.Errorf("No regulation.bin in %s or its Game subfolder. Select the ELDEN RING installation folder or Game directory.", root)
	}
	p := filepath.Join(f.Root, "oo2core_6_win64.dll")
	if regularFile(p) {
		f.Oodle = p
	} else {
		f.Missing = append(f.Missing, "oo2core_6_win64.dll (needed for Kraken compression)")
	}
	msgDir := filepath.Join(f.Root, "msg", "engus")
	for _, stem := range messageStems {
		found := false
		for _, ext := range []string{".msgbnd.dcx", ".msgbnd"} {
			p := filepath.Join(msgDir, stem+ext)
			if regularFile(p) {
				f.Messages = append(f.Messages, p)
				found = true
				break
			}
		}
		if !found {
			label := filepath.Join("msg", "engus", stem+".msgbnd.dcx")
			if stem != "item" {
				label += " (optional DLC)"
			}
			f.Missing = append(f.Missing, label)
		}
	}
	for _, stem := range archiveOrder {
		if regularFile(filepath.Join(f.Root, stem+".bhd")) || regularFile(filepath.Join(f.Root, stem+".bdt")) {
			f.Packed = true
			break
		}
	}
	return f, nil
}

type gameDatabase struct {
	Items    []Item
	Names    Names
	Loaded   []string
	Failures []string
}

func readGameFiles(f gameFiles) (gameDatabase, error) {
	var d gameDatabase
	a, e := regulation(f.Regulation)
	if e != nil {
		return d, fmt.Errorf("Regulation: %w", e)
	}
	d.Items = a
	d.Names = Names{}
	// Loose files are explicit overrides. Do not silently substitute vanilla names
	// for a present but corrupt modded file.
	loose := map[string]string{}
	var missing []string
	for _, p := range f.Messages {
		loose[strings.TrimSuffix(strings.TrimSuffix(filepath.Base(p), ".dcx"), ".msgbnd")] = p
	}
	for _, s := range messageStems {
		if loose[s] == "" {
			missing = append(missing, s)
		}
	}
	packed := map[string]packedMessage{}
	if f.Packed && len(missing) > 0 {
		var errs []string
		packed, errs = packedMessages(f.Root, missing)
		d.Failures = append(d.Failures, errs...)
	}
	for _, s := range messageStems {
		var m Names
		var e error
		var source string
		if p := loose[s]; p != "" {
			source = p
			m, e = loadNames(p)
		} else if v, ok := packed[s]; ok {
			source = v.source
			m, e = loadNamesBytes(v.data, v.source)
		} else {
			continue
		}
		if e != nil {
			d.Failures = append(d.Failures, filepath.Base(source)+": "+e.Error())
			continue
		}
		mergeNames(d.Names, m)
		d.Loaded = append(d.Loaded, source)
	}
	applyNames(d.Items, d.Names)
	return d, nil
}
func discoverySummary(f gameFiles, d gameDatabase) string {
	var s strings.Builder
	fmt.Fprintf(&s, "Game folder: %s\r\n\r\nRegulation: loaded (%d rows)\r\n", f.Root, len(d.Items))
	if f.Oodle != "" {
		s.WriteString("Oodle: located\r\n")
	} else {
		s.WriteString("Oodle: not found\r\n")
	}
	n := 0
	unclassified := 0
	for _, v := range d.Items {
		if (v.Category == "Weapon" || v.Category == "Armor" || v.Category == "Goods") && !v.Classified {
			unclassified++
		}
		if v.Name != "" {
			n++
		}
	}
	if unclassified > 0 {
		fmt.Fprintf(&s, "WARNING: %d rows have an unsupported classification layout; slot compatibility is not verified for those rows.\r\n", unclassified)
	}
	fmt.Fprintf(&s, "Named rows: %d\r\nMessage archives loaded: %d\r\n", n, len(d.Loaded))
	for _, p := range d.Loaded {
		if strings.Contains(p, ".bdt:") {
			fmt.Fprintf(&s, "  %s (packed)\r\n", p)
		} else {
			fmt.Fprintf(&s, "  %s (loose)\r\n", filepath.Base(p))
		}
	}
	var missing []string
	for _, m := range f.Missing {
		found := false
		for _, p := range d.Loaded {
			if strings.Contains(m, filepath.Base(p)) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, m)
		}
	}
	if len(missing) > 0 {
		s.WriteString("\r\nLoose files not found / resources not loaded:\r\n")
		for _, m := range missing {
			fmt.Fprintf(&s, "  %s\r\n", m)
		}
	}
	if len(d.Failures) > 0 {
		s.WriteString("\r\nCould not read:\r\n")
		for _, m := range d.Failures {
			fmt.Fprintf(&s, "  %s\r\n", m)
		}
	}
	if len(d.Loaded) == 0 || n == 0 {
		s.WriteString("\r\nID browsing is still available. Use Add item messages to import loose message binders.")
	}
	if len(f.Messages) < 3 && f.Packed {
		s.WriteString("\r\nPacked game archives detected. Missing loose messages are searched in BHD/BDT pairs. Only requested resources are read; no files are extracted to disk.")
	}
	return s.String()
}
