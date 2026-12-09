package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed template.html
var embeddedEditor []byte

const cleanHash = "b8cdab84c0772f66811fdc5176a381877ca6657b37d420cc2c1562a90d63870e"

type record struct {
	Category     string   `json:"category"`
	ID           int32    `json:"id"`
	Name         string   `json:"name,omitempty"`
	InternalName bool     `json:"internalName,omitempty"`
	Group        string   `json:"group,omitempty"`
	Subtype      string   `json:"subtype,omitempty"`
	Quick        bool     `json:"quick,omitempty"`
	Icon         uint16   `json:"icon,omitempty"`
	FemaleIcon   uint16   `json:"femaleIcon,omitempty"`
	Weight       *float64 `json:"weight,omitempty"`
	Requirements []uint8  `json:"-"`
	Req          []int    `json:"requirements,omitempty"`
	Memory       uint8    `json:"memoryCost,omitempty"`
	Upgrades     []int    `json:"upgrades,omitempty"`
	Affinity     string   `json:"affinity,omitempty"`
	Origin       int32    `json:"origin,omitempty"`
}
type payload struct {
	SourceName    string            `json:"sourceName,omitempty"`
	Format        int               `json:"format"`
	Hash          string            `json:"regulationSHA256"`
	Status        string            `json:"status"`
	Named         int               `json:"named"`
	InternalNames int               `json:"internalNames"`
	Rows          []record          `json:"rows"`
	Icons         map[string]string `json:"icons"`
	Sources       []string          `json:"sources,omitempty"`
	MissingIcons  int               `json:"missingIcons"`
	IconWarnings  []string          `json:"iconWarnings,omitempty"`
}

func exportRows(items []Item) []record {
	byID := map[int32]Item{}
	for _, v := range items {
		if v.Category == "Weapon" {
			byID[v.ID] = v
		}
	}
	out := make([]record, 0, len(items))
	for _, v := range items {
		c := strings.ToLower(v.Category)
		if v.Ammo != "" {
			c = strings.ToLower(v.Ammo)
		}
		r := record{Category: c, ID: v.ID, Name: strings.TrimSpace(v.Name), InternalName: v.NameRejected, Group: v.Group, Subtype: v.Subtype, Quick: v.QuickEquip, Icon: v.IconID, FemaleIcon: v.IconFemale, Memory: v.MemoryCost}
		if v.WeightKnown {
			w := v.Weight
			r.Weight = &w
		}
		if v.RequirementsKnown {
			for _, n := range v.Requirements {
				r.Req = append(r.Req, int(n))
			}
		}
		if v.WeaponMetadata {
			r.Upgrades = upgradeOptions(v, false)
			r.Affinity = affinityLabel(v)
			if v.AffinityFamily {
				r.Origin = v.WeaponOrigin
				if r.Name == "" && !r.InternalName {
					if b := byID[v.WeaponOrigin]; usableItemName(b.Name) {
						r.Name = b.Name + " (" + r.Affinity + ")"
					}
				}
			}
		}
		out = append(out, r)
	}
	return out
}
func main() {
	if len(os.Args) == 2 && strings.EqualFold(filepath.Ext(os.Args[1]), ".zip") {
		err := droppedZIP(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
		}
		fmt.Print("Press Enter to close...")
		fmt.Scanln()
		if err != nil {
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}
func run() error {
	zipPath := flag.String("zip", "", "Game data ZIP (modded or vanilla)")
	game := flag.String("game", "", "Clean Elden Ring Game folder")
	reg := flag.String("regulation-only", "", "Development mode: export regulation metadata without names/icons")
	editor := flag.String("editor", "", "Optional editor template")
	out := flag.String("out", "", "Output standalone HTML")
	flag.Parse()
	if *zipPath != "" {
		return buildZIPLogged(*zipPath, *game, *editor, *out)
	}
	if *out == "" {
		*out = "ClassEditor_Vanilla.html"
	}
	var p payload
	p.Format = 1
	p.Icons = map[string]string{}
	var root string
	var items []Item
	var err error
	var path string
	if *reg != "" {
		path = *reg
		p.Status = "regulation-only"
	} else {
		if *game == "" {
			return fmt.Errorf("specify -game with your clean game folder")
		}
		f, e := discoverGame(*game)
		if e != nil {
			return e
		}
		root = f.Root
		path = f.Regulation
		p.Status = "local-game-files"
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	p.Hash = fmt.Sprintf("%x", sha256.Sum256(b))
	if p.Hash != cleanHash {
		return fmt.Errorf("regulation SHA-256 differs from the known vanilla reference. Use the matching unmodified version; no catalog was written. Hash: %s", p.Hash)
	}
	fmt.Println("Verified regulation matches reference:", p.Hash)
	if *reg != "" {
		items, err = regulation(path)
	} else {
		f, e := discoverGame(root)
		if e != nil {
			return e
		}
		setOodle(f.Oodle)
		d, e := readGameFiles(f)
		if e != nil {
			return e
		}
		fmt.Println(discoverySummary(f, d))
		if len(d.Loaded) != 3 || len(d.Failures) > 0 {
			return fmt.Errorf("all three item message binders must be loaded without errors; check clean game resources and Oodle")
		}
		items = d.Items
		for _, s := range d.Loaded {
			p.Sources = append(p.Sources, filepath.Base(s))
		}
	}
	if err != nil {
		return err
	}
	p.Rows = exportRows(items)
	for _, r := range p.Rows {
		if r.Name != "" {
			p.Named++
		}
		if r.InternalName {
			p.InternalNames++
		}
	}
	fmt.Printf("Excluded placeholder names: %d (raw parameter IDs retained)\n", p.InternalNames)
	if *reg == "" {
		if p.Named == 0 {
			return fmt.Errorf("no named items recovered")
		}
		fmt.Println("Loading icons (BC1/BC2/BC3/BC7)...")
		collectIcons(root, &p)
		fmt.Printf("Named rows: %d, decoded icons: %d, unavailable icons: %d\n", p.Named, len(p.Icons), p.MissingIcons)
		if len(p.Icons) == 0 {
			fmt.Println("WARNING: no icons recovered. Exporting the complete named catalog without artwork.")
		}
		for _, w := range p.IconWarnings {
			fmt.Println("Icon diagnostic:", w)
		}
	}
	return writeCatalog(p, *editor, *out)
}

func writeCatalog(p payload, editor, out string) error {
	js, e := json.Marshal(p)
	if e != nil {
		return e
	}
	html := embeddedEditor
	if editor != "" {
		html, e = os.ReadFile(editor)
		if e != nil {
			return e
		}
	}
	start := []byte(`<script id="vanillaData" type="application/json">`)
	i := bytes.Index(html, start)
	if i < 0 {
		return fmt.Errorf("missing vanillaData marker")
	}
	i += len(start)
	j := bytes.Index(html[i:], []byte("</script>"))
	if j < 0 {
		return fmt.Errorf("missing vanillaData closing tag")
	}
	var final bytes.Buffer
	final.Write(html[:i])
	final.Write(js)
	final.Write(html[i+j:])
	f, e := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		return e
	}
	if _, e = f.Write(final.Bytes()); e != nil {
		f.Close()
		os.Remove(out)
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	fmt.Printf("Written %s (%d rows, %d bytes)\n", out, len(p.Rows), final.Len())
	return nil
}

// Icon failures must never discard an otherwise usable named catalog.
func collectIcons(root string, p *payload) {
	if p.Icons == nil {
		p.Icons = map[string]string{}
	}
	seen := map[uint16]bool{}
	for _, r := range p.Rows {
		if r.Name == "" {
			continue
		}
		for _, id := range []uint16{r.Icon, r.FemaleIcon} {
			if id != 0 && id != 65535 {
				seen[id] = true
			}
		}
	}
	lib, e := loadIconLibrary(root)
	if e != nil {
		p.MissingIcons = len(seen)
		p.IconWarnings = append(p.IconWarnings, e.Error())
		return
	}
	formats := map[string]int{}
	for _, b := range lib.textures {
		if len(b) < 128 {
			formats["short DDS"]++
			continue
		}
		f := string(b[84:88])
		if f == "DX10" && len(b) >= 148 {
			f = fmt.Sprintf("DXGI %d", le.Uint32(b[128:]))
		}
		formats[f]++
	}
	p.IconWarnings = append(p.IconWarnings, fmt.Sprintf("Atlas textures: %d; matched layout tiles: %d; requested unique icons: %d", len(lib.textures), len(lib.tiles), len(seen)))
	keys := []string{}
	for k := range formats {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		p.IconWarnings = append(p.IconWarnings, fmt.Sprintf("Texture format %s: %d atlases", k, formats[k]))
	}
	errs := map[string]int{}
	examples := map[string]string{}
	ids := []int{}
	for id := range seen {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	for _, n := range ids {
		id := uint16(n)
		if _, ok := lib.tiles[id]; !ok {
			errs["Icon absent from layout"]++
			p.MissingIcons++
			continue
		}
		img, e := lib.get(id)
		if e == nil {
			var buf bytes.Buffer
			e = png.Encode(&buf, img)
			if e == nil {
				p.Icons[fmt.Sprint(id)] = base64.StdEncoding.EncodeToString(buf.Bytes())
				continue
			}
		}
		p.MissingIcons++
		k := e.Error()
		errs[k]++
		if examples[k] == "" {
			examples[k] = fmt.Sprintf("icon %d (%s)", id, lib.tiles[id].texture)
		}
	}
	keys = nil
	for k := range errs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		p.IconWarnings = append(p.IconWarnings, fmt.Sprintf("%s: %d%s", k, errs[k], func() string {
			if examples[k] != "" {
				return " (example: " + examples[k] + ")"
			}
			return ""
		}()))
	}
}
