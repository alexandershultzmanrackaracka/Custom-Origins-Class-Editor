# Building and verifying Custom Origins

## Core (Probe 0.34-test)

Requires LLVM clang and lld-link. In a terminal with LLVM on PATH, change directory to `source/core` and run the commands in `BUILD.txt`. The verified build used clang/LLD 17.0.0, targeting Windows x64. The build produces an unsigned DLL. The linker timestamp naturally differs between builds; compare against the exact published file with a PE-aware comparison, rather than claiming identical full-file hashes. Do not modify the original DLL to make the hashes match.

Host fixture tests (Linux x64): from `source/core`, compile and run each of `compatibility_test.c`, `live_row_test.c` and `registry_test.c` using `clang -O2 -fshort-wchar <file> -o <test-executable>`. The tests are independent of the game and are not a substitute for a Windows runtime test.

## Gallery (Phase 11H)

`source/gallery_phase11c` is an earlier source snapshot, not the full source of the current Gallery. `source/gallery_patches/patch_gallery.py` and `source/patch_gallery_config.py` are the original release patch scripts for 11G and 11H. The archived Phase 11F binary is a required input for historical binary reproduction, not a source file. Its SHA-256 is `0cc176eb6ff082672c60574bd91182d1dc40d0b6ec58faf22b9bf83249eb2485`. It was contained in the original `CustomOrigins_Source_Editor155.zip` at `reference/Phase11F_CustomOriginsGallery.dll`. It is deliberately excluded from this repository. Review any binary privately in a controlled environment rather than executing it. The reproduction procedure is documented in `docs/previous_source_archive_README.txt`.

The Phase 11I experimental Gallery performance patch is archived separately. It is not part of the current 11H build and should not be applied to the working renderer.

## Editor 1.5.5

Install Go 1.23 or later. From `source/editor`, use the explicit file list (the directory contains alternate historical entrypoints):

```powershell
go build -trimpath -ldflags="-s -w" -o ../BuildClassEditor.exe catalog_builder.go zip_catalog.go core.go classification.go equipment.go weapons.go memory.go icons.go bc7.go archive.go archive_keys.go discovery.go ini.go editor_fields.go editor.go catalog_oodle_windows.go kraken_windows.go replace_windows.go
```

On Linux, tests were run with `go test $(ls *.go | grep -vE '(_windows.go|^main_linux.go)$')`; the plain `go test ./...` is not supported by this recovered directory because of duplicate entrypoints. `node test_html.cjs` checks the HTML editor. See `docs/release_Editor_README.txt` for full original usage and dependency notes. Oodle is obtained from the user's trusted game installation; it is not shipped here.
