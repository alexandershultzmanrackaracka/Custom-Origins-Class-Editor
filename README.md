# Custom Origins — Class Editor

**A customizable character creation editor for Elden Ring by ImAlexander**

The Custom Origins Class Editor provides an intuitive interface for creating, editing and exporting custom Origin configurations. Customize starting attributes, equipment, weapons, armor, spells, talismans, inventory and starting runes without manually editing INI files.

The editor also supports generating personalized item catalogs from vanilla or modded Elden Ring game resources, including item names and icons.

This repository contains the editor source only, not the native in-game runtime. The root `CustomOriginsProbe.ini` is an example configuration and regression-test fixture. The editor's 32-Origin limit describes configuration authoring; actual in-game support depends on the separately installed runtime.

## Features

- Create and customize up to 32 unique Origins.
- Configure starting attributes, equipment and inventory.
- Customize weapon affinities and reinforcement levels.
- Configure sorceries, incantations and memory slots.
- Import and export existing Origin configurations.
- Generate item catalogs from vanilla or modded game resources.
- Display supported item names and icons.
- Fully offline HTML interface.
- No web server or internet connection required during use.

## Source and release status

| Component | Version | Language |
| --- | --- | --- |
| BuildClassEditor.exe | 1.5.5 | Go |
| ClassEditor.html | 1.5.5 | HTML, CSS and JavaScript |
| Catalog Builder | 1.5.5 | Go |

Complete editor source code is available, including the catalog generator, archive readers, icon decoders and HTML template.

## Building from source — Windows x64

### 1. Install the required tools

- [Go 1.23 or later](https://go.dev/dl/)
- [Node.js](https://nodejs.org/) — optional, for HTML regression testing.

Ensure Go is available on your PATH by opening PowerShell and running:

```powershell
go version
```

### 2. Download the repository

On GitHub, select **Code → Download ZIP**, then extract the repository.

Open the extracted directory in File Explorer, type `powershell` into the address bar and press Enter.

Create an output directory:

```powershell
New-Item -ItemType Directory -Force build | Out-Null
```

### 3. Compile the catalog builder

From the repository root, run:

```powershell
Set-Location source/editor
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -trimpath -ldflags="-s -w" -o ../../build/BuildClassEditor.exe catalog_builder.go zip_catalog.go core.go classification.go equipment.go weapons.go memory.go icons.go bc7.go archive.go archive_keys.go discovery.go ini.go editor_fields.go editor.go catalog_oodle_windows.go kraken_windows.go replace_windows.go
Remove-Item Env:GOOS, Env:GOARCH
Set-Location ../..
```

**Output:** `build/BuildClassEditor.exe`

The explicit source file list is required because the directory contains alternate historical entry points.

No Elden Ring game archives, Oodle DLL or populated item catalog are required to compile the executable.

## Using the standalone editor

Open `ClassEditor.html` directly in your preferred web browser.

The standalone editor supports manual item ID editing and INI import/export without requiring installation or compilation. It does not include a populated item-name and icon catalog.

To modify the generated editor interface, edit `source/editor/template.html`, rebuild the executable and regenerate your catalog.

## Generating a custom item catalog

The catalog builder supports both vanilla and modded Elden Ring resources.

Prepare a ZIP containing the following files:

```text
regulation.bin
msg/engus/item.msgbnd.dcx
msg/engus/item_dlc01.msgbnd.dcx
msg/engus/item_dlc02.msgbnd.dcx
menu/hi/01_common.tpf.dcx
menu/hi/01_common.sblytbnd.dcx
```

`regulation.bin` is required. Message binders provide item names, while the matching texture and layout files provide item icons.

A complete `menu/lo` texture and layout pair is also supported.

### Generating the editor

1. Drag your prepared ZIP onto `BuildClassEditor.exe`.
2. When prompted, enter the path to your Elden Ring `Game` directory.
3. Allow the catalog builder to process the supplied resources.
4. Open the generated `<ZIP name>_ClassEditor.html`.
5. Create or customize your Origins.
6. Export your completed INI configuration.

The generated HTML file is placed beside the original ZIP.

If catalog generation encounters issues, review the accompanying log file.

### Optional command-line usage

```powershell
.\build\BuildClassEditor.exe -zip "C:\Mods\MyOverhaul.zip" -game "C:\Games\ELDEN RING\Game"
```

## Compatibility and limitations

- Supports one effective regulation file per catalog.
- Supports known Elden Ring parameter layouts and English item message binders.
- Supports modded items when their corresponding resources are supplied.
- Missing resources may be supplied by the selected local game installation.
- Does not merge multiple regulation files.
- Does not execute DLLs or scripts contained in the supplied ZIP.
- Custom item names and icons depend on the availability of matching game resources.

## Development and testing

Optional regression tests can be performed using Go and Node.js on Linux or WSL.

From the repository root:

```bash
cd source/editor
go test $(ls *.go | grep -vE '(_windows.go|^main_linux.go)$')
node test_html.cjs
```

The explicit Go test file selection avoids conflicts with alternate historical entry points.

## Distribution and credits

Custom Origins Class Editor is an unofficial fan project developed by **ImAlexander**.

This project is not affiliated with FromSoftware or Bandai Namco.

Existing third-party license notices, including the Zstandard-derived Go source license, are retained. No project-wide license has currently been selected.

Elden Ring game archives, executables, Oodle DLLs, pre-extracted item catalogs and personal save files are not included. Users should generate their catalogs locally using game resources they are authorized to use.
