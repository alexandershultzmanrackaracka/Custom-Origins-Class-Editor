# Custom Origins — Elden Ring

**A native character creation overhaul by ImAlexander**

Custom Origins replaces the fixed starting-class roster with configurable Origins. Define custom names, descriptions, attributes, equipment, spells, inventory and starting runes; use the Class Editor to create and export INI configurations. The current runtime supports up to 32 Origins and live 3D character previews. Use only in offline or private modded sessions.

## Source and release status

| Component | Available source | Build status |
| --- | --- | --- |
| CustomOriginsProbe.dll | Core 0.34-test | Complete recovered source; Windows x64 build verified against the reviewed DLL, excluding the PE linker timestamp. |
| CustomOriginsGallery.dll | Phase 11C | Historical source builds successfully; it is not the current Phase 11H implementation. |
| Gallery Phase 11H | Phase 11G/11H patch history | Exact binary reproduction previously verified using the archived Phase 11F binary; not a complete source-only build. |
| BuildClassEditor.exe | Editor 1.5.5 | Go source and Windows x64 cross-build verified. |
| ClassEditor.html | Editor 1.5.5 | Standalone HTML/JavaScript; no compilation required. |

**Important:** The intermediate Gallery Phase 11D–11F C source has not been recovered. The historical Gallery is limited to eight Origins and uses legacy settings. Do not substitute it for the current 32-Origin Gallery in an existing installation. The experimental Phase 11I Gallery performance patch is historical material, not the current release.

## Repository layout

```text
Custom-Origins/
├── README.md
├── BUILD.md
├── SECURITY.md
├── SHA256SUMS.txt
├── ClassEditor.html
├── CustomOriginsProbe.ini
├── docs/
└── source/
    ├── core/
    ├── core_v0.33/
    ├── editor/
    ├── gallery_phase11c/
    ├── gallery_patches/
    └── patch_gallery_config.py
```

## Building from source (Windows x64)

### 1. Install the build tools

- [LLVM](https://github.com/llvm/llvm-project/releases): install the Windows x64 tools, including `clang` and `lld-link`. LLVM 17.0.0 was used for the verified Probe build.
- [Go](https://go.dev/dl/): version 1.23 or later for the Class Editor catalog builder.
- [Python](https://www.python.org/downloads/): Python 3 for optional historical verification scripts.
- [Node.js](https://nodejs.org/): optional, for HTML editor tests.

Ensure LLVM and Go are on your PATH. Open a new PowerShell window and verify the installations:

```powershell
clang --version
lld-link /version
go version
```

For optional tests and scripts, check `python --version` and `node --version` as well. The native components use a freestanding C/assembly build and the included Windows import definition files; a Visual Studio project is not required for these commands.

### 2. Download the repository

On GitHub, select **Code → Download ZIP**, then extract it. Open the extracted directory containing this README in File Explorer. Type `powershell` into the address bar and press Enter. The commands below assume that PowerShell starts at this repository root.

Alternatively, if you already have Git installed, clone your repository using its GitHub URL and change into the cloned directory.

Create a separate output directory so that generated files are not mixed with source files:

```powershell
New-Item -ItemType Directory -Force build | Out-Null
```

### 3. Build CustomOriginsProbe.dll (Core 0.34-test)

From the repository root, run the following commands one at a time. Stop if any command reports an error.

```powershell
Set-Location source/core
clang --target=x86_64-pc-windows-msvc -O2 -ffreestanding -fno-builtin -fno-stack-protector -c probe.c -o probe.obj
lld-link /lib /def:kernel32.def /machine:x64 /out:kernel32.lib
lld-link /lib /def:user32.def /machine:x64 /out:user32.lib
lld-link /dll /entry:DllMain /nodefaultlib /machine:x64 /dynamicbase /nxcompat /out:CustomOriginsProbe.dll probe.obj kernel32.lib user32.lib
Copy-Item CustomOriginsProbe.dll ../../build/CustomOriginsProbe.dll
Set-Location ../..
```

**Output:** `build/CustomOriginsProbe.dll`

These are the recovered build commands in `source/core/BUILD.txt`, with an added output copy. `source/core_v0.33` contains the previous snapshot for comparison and uses its own `BUILD.txt`. The flags are retained for historical build reproduction, not presented as a hardened production compiler configuration. A different compiler version or linker timestamp can change the file hash.

### 4. Build the historical Gallery (Phase 11C only)

The recovered Gallery source contains the renderer, roster filter, assembly stubs and embedded shader headers. The following commands were cross-compiled and linked successfully against the recovered snapshot using LLVM.

```powershell
Set-Location source/gallery_phase11c
clang --target=x86_64-pc-windows-msvc -O2 -ffreestanding -fno-builtin -fno-stack-protector -c GalleryRoster.c -o GalleryRoster.obj
clang --target=x86_64-pc-windows-msvc -O2 -ffreestanding -fno-builtin -fno-stack-protector -c GallerySurfaceBind.c -o GallerySurfaceBind.obj
clang --target=x86_64-pc-windows-msvc -c stub.s -o stub.obj
clang --target=x86_64-pc-windows-msvc -c roster_stub.s -o roster_stub.obj
lld-link /lib /def:kernel32.def /machine:x64 /out:kernel32.lib
lld-link /dll /entry:DllMain /nodefaultlib /machine:x64 /dynamicbase /nxcompat /out:CustomOriginsGallery.dll GalleryRoster.obj GallerySurfaceBind.obj stub.obj roster_stub.obj kernel32.lib
New-Item -ItemType Directory -Force ../../build/historical-gallery-11c | Out-Null
Copy-Item CustomOriginsGallery.dll ../../build/historical-gallery-11c/CustomOriginsGallery.dll
Set-Location ../..
```

**Output:** `build/historical-gallery-11c/CustomOriginsGallery.dll`

This build is provided for development and independent source review. It is not a compatible replacement for the current Gallery. The original Phase 11C runtime expected eight sequential slots, `VisibleOrigins=8`, and legacy native-gallery configuration keys; see `docs/gallery_phase11c_README.txt`.

#### Current Gallery (Phase 11H)

The current Gallery cannot be freshly compiled from the files in this repository alone. Its intermediate source is missing. The archived release patch scripts and input/output hashes are documented in `docs/previous_source_archive_README.txt` and `docs/VERIFICATION.md`. The necessary historical binary input is not included. Reproducing a binary from another binary and patches is not equivalent to compiling it from source, and does not establish its security. Do not apply the experimental Phase 11I patch to a working release.

### 5. Build BuildClassEditor.exe (version 1.5.5)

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

The explicit list is required because the recovered directory also contains alternate historical entrypoints. Do not replace it with `go build .` or `go build ./...`. The executable embeds `source/editor/template.html`. No game archives, Oodle DLL or populated item catalog are needed to compile it. Those resources are used when generating a catalog from your own game installation.

### 6. Use or edit ClassEditor.html

Open `ClassEditor.html` in a web browser. No web server, Node.js build, or installation is required. The standalone editor supports manual ID editing and INI import/export but does not contain the populated item-name/icon catalog.

The catalog builder embeds `source/editor/template.html`. If you change that template, rebuild the EXE and regenerate catalog HTML to include your changes. The standalone HTML is a separate file; update it separately if you want the same changes there.

## Generating a game-data catalog

Prepare a ZIP containing one effective set of Elden Ring game resources. The recommended layout is:

```text
regulation.bin
msg/engus/item.msgbnd.dcx
msg/engus/item_dlc01.msgbnd.dcx
msg/engus/item_dlc02.msgbnd.dcx
menu/hi/01_common.tpf.dcx
menu/hi/01_common.sblytbnd.dcx
```

`regulation.bin` is required. Matching message binders supply names; the matching texture/layout pair supplies icons. The builder also supports a complete `menu/lo` pair. Missing resources can sometimes be supplied by the selected local game installation.

1. Drag the ZIP onto `build/BuildClassEditor.exe` in Windows Explorer.
2. When prompted, enter the path to your trusted Elden Ring `Game` directory. This provides the installed Oodle decoder and optional fallback resources.
3. Open the generated `<ZIP name>_ClassEditor.html` beside the ZIP.
4. Create or edit your Origins, then export the INI.
5. Review the accompanying `.log` if names, icons or catalog generation fail.

Optional PowerShell invocation from the repository root:

```powershell
.\build\BuildClassEditor.exe -zip "C:\Mods\MyOverhaul.zip" -game "C:\Games\ELDEN RING\Game"
```

The builder reads one effective regulation; it does not merge mods or execute DLLs or scripts contained in the ZIP. Only supported English item binders and known Elden Ring parameter layouts are supported. See `docs/release_Editor_README.txt` for full usage and limitations. Generate catalogs locally from game files you are authorized to use.

## Build outputs and runtime installation

| Output | Purpose |
| --- | --- |
| `build/CustomOriginsProbe.dll` | Core runtime |
| `build/historical-gallery-11c/CustomOriginsGallery.dll` | Historical renderer for development only |
| `build/BuildClassEditor.exe` | Catalog builder |
| `ClassEditor.html` | Standalone manual editor |
| `CustomOriginsProbe.ini` | Example configuration supplied with the repository |

A complete current runtime installation requires matching Probe and current Gallery release DLLs; the historical Gallery built above is not sufficient. For an independently reviewed, compatible release, keep both DLLs together with `CustomOriginsProbe.ini`, load Probe before Gallery with your mod loader, and disable obsolete standalone Gallery helpers. Back up existing configurations and saves. Do not load old and integrated Gallery helpers simultaneously. The example INI should not overwrite a personal configuration unintentionally.

## Tests and verification

The original verification used Linux x64 host tests and Windows x64 cross-compilation; it did not execute the game or perform a full malware audit. The following optional commands are for Linux/WSL with LLVM, Go and Node installed. Run from the repository root:

```bash
cd source/core
for test in compatibility_test live_row_test registry_test; do
  clang -O2 -fshort-wchar "$test.c" -o "/tmp/$test" || exit 1
  "/tmp/$test" || exit 1
done
cd ../editor
go test $(ls *.go | grep -vE '(_windows.go|^main_linux.go)$')
node test_html.cjs
cd ../..
```

Use the explicit Go test file selection because of the alternate entrypoints. The historical Gallery selection/reset fixture tests also previously passed; the layout integration fixture was unavailable. These checks do not establish in-game behavior. The historical Gallery build commands above were additionally compiled and linked when preparing this README; Windows execution was not tested.

To calculate the SHA-256 of a built DLL on Windows:

```powershell
Get-FileHash .\build\CustomOriginsProbe.dll -Algorithm SHA256
```

`SHA256SUMS.txt` identifies the reviewed release DLLs, not the new outputs of every local build. A fresh Probe build previously matched all bytes except the PE COFF timestamp. Compare with a PE-aware tool and do not alter the original release file to force a hash match. The Gallery verification used a historical binary input and cannot demonstrate full source-to-binary equivalence. See [verification details](docs/VERIFICATION.md).

## Security and transparency

Custom Origins uses native function hooks and memory access to modify the game's character creation system. Antivirus engines may classify such behavior as suspicious. The reviewed DLLs received detections; no vendor false-positive verdict is established in this repository. Static inspection and build provenance are not substitutes for independent security analysis.

Do not disable antivirus or circumvent Nexus Mods quarantine. Request independent review from Nexus Mods and the relevant antivirus vendors. Report security concerns using the guidance in [SECURITY.md](SECURITY.md). The source-only repository does not contain the flagged runtime binaries.

## Distribution and credits

Custom Origins is an unofficial fan project by ImAlexander, not affiliated with FromSoftware or Bandai Namco. No project-wide license has been selected. Existing third-party license notices, including the Zstandard-derived Go source license under `source/editor/zstd/`, are retained. Review rights to redistribute upstream code, game-derived shader/layout/parameter data and archive key tables before public publication. No standalone game archives, game executable, Oodle DLL, pre-extracted icon catalog or personal save files are included.

For the original build notes, see [BUILD.md](BUILD.md). For source history, see the [documentation folder](docs/).
