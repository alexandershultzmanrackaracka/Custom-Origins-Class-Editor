CUSTOM ORIGINS — Drag-and-drop game data catalog builder v1.5.5

QUICK START
1. Extract this distribution. BuildClassEditor.exe is standalone and contains
   the editor template; the source folder is optional.
2. Create a ZIP of the game's effective regulation and matching game resources.
   Drop the ZIP onto BuildClassEditor.exe in Windows Explorer.
3. Enter the path to your trusted Elden Ring Game folder when prompted. This
   supplies the installed Oodle decoder and optionally fills absent archives.
   Leave the path blank to attempt a self-contained ZIP (Kraken requires Oodle).
4. Open <ZIP name>_ClassEditor.html, created beside the ZIP. A matching .log
   lists detected resources, fallback sources, row counts and icon diagnostics.
   Repeated builds choose a new filename, leaving existing editors intact.

RECOMMENDED ZIP CONTENTS (one effective set, with or without an outer folder)
  regulation.bin                         REQUIRED
  msg/engus/item.msgbnd.dcx
  msg/engus/item_dlc01.msgbnd.dcx
  msg/engus/item_dlc02.msgbnd.dcx
  menu/hi/01_common.tpf.dcx
  menu/hi/01_common.sblytbnd.dcx
  (menu/lo is also supported as a complete atlas/layout pair.)

The imported regulation is authoritative. Any compatible Elden Ring regulation
is accepted in ZIP mode; no vanilla checksum restriction. Names are matched to
parameter category and ID. Supplied message binders override local fallback
names; missing binders may come from the selected local installation. A broken
supplied message binder is an error, not silently replaced. At least some valid
named items are required. Placeholder names remain hidden by default. If no ZIP
icon files are provided, the local game atlas and layout may be used; custom
icons may be missing or incorrect. An incomplete ZIP icon pair is never mixed
with the local atlas/layout. Failed icon extraction does not prevent output.

Only selected game data files are staged in a private temporary folder; the
ZIP's DLLs, executables, scripts, other languages and unrelated files are not
extracted or executed. Duplicate candidate resources are rejected. Do not use
packs from untrusted sources. Original game files are not modified.

Only supported English item binders and known Elden Ring parameter layouts are
supported; this is not a universal parser for other game versions or formats.
ZIPs containing only separately unpacked FMGs/DDS files, nested ZIP archives,
RAR/7z, multiple alternate regulations, or mod-manager load-order recipes must
first be prepared as a single effective game data set. The builder does not
merge regulations. The HTML retains one blank initial origin, the existing
32-class editor limit and the simplified clean INI format. The native scrolling gallery supports up to 32 origins. The matching DLLs are supplied in the release package. The finished HTML operates offline.

ADVANCED COMMAND LINE
BuildClassEditor.exe -zip "C:\Mods\MyOverhaul.zip" -game "C:\Games\ELDEN RING\Game"
Optional -out "C:\Mods\MyEditor.html". Existing output files are never overwritten.
The existing verified vanilla directory mode is still available with -game
without -zip (matching reference checksum required in that mode).

PUBLIC DISTRIBUTION
Distribute only game assets that you have permission to redistribute. The
builder contains no game texture or message archives, no Oodle DLL, and no
pre-extracted game catalog. Users may generate a catalog locally.

VALIDATION
Windows x64 executable cross-compiled; Go tests passed, including ZIP path
normalization, resource selection, duplicate rejection, ignoring archive DLLs,
missing messages and generation from a real regulation plus synthetic message
fixture. The Windows Explorer drag-and-drop workflow, Oodle decoding on Windows
and complete real-world modded ZIP extraction remain untested here.

BUILD SOURCE
Go 1.23+. From source/editor/ (Windows):
go build -trimpath -ldflags="-s -w" -o ../BuildClassEditor.exe catalog_builder.go zip_catalog.go core.go classification.go equipment.go weapons.go memory.go icons.go bc7.go archive.go archive_keys.go discovery.go ini.go editor_fields.go editor.go catalog_oodle_windows.go kraken_windows.go replace_windows.go
The included editor template is embedded in the executable. Existing third-party
Zstandard-derived source and license are retained under source/zstd/.


VERSION 1.5.5 — BASE RELEASE
The sole public General setting is SeamlessCompatibility (0=auto, 1=force).
Slot00 through Slot31 determine roster size. Legacy feature keys are ignored on import and removed on export. Install both bundled runtime DLLs.

EDITOR IMPROVEMENTS (1.5.4–1.5.5)
ClassEditor.html is included for manual ID editing without game resources.
BuildClassEditor.exe embeds that same updated template; regenerate previously
built catalog HTML to get the fixes. Roster warnings now reflect the 32-class
limit. Text lengths, level/stat consistency and numeric bounds are validated.
INI export uses UTF-16LE with BOM for Windows profile API compatibility.
The standalone HTML has no item catalog or icons until generated from your
own game files. Name/icon lookup requires a named catalog.

Version 1.5.5 removes the class randomization feature entirely. Manual creation,
duplication, catalog lookup and INI import/export remain available.
