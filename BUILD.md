# Building the Class Editor (v1.5.5)

Install Go 1.23 or later. Follow the Windows x64 build commands in [README.md](README.md). Use the explicit source file list there, because this directory includes alternative historical entry points. The output is `build/BuildClassEditor.exe`; the HTML template is embedded from `source/editor/template.html`.

No game files are required to compile. Catalog generation uses resources from the user's own trusted game installation, including its installed Oodle decoder when needed. See [editor usage notes](docs/release_Editor_README.txt).

## Offline tests (Linux or WSL)

Install Go and optionally Node.js. From the repository root:

```bash
cd source/editor
go test $(ls *.go | grep -vE '(_windows.go|^main_linux.go)$')
node test_html.cjs
```

Keep `CustomOriginsProbe.ini` at the repository root: `release_test.go` uses it as an example fixture. `ClassEditor.html` is the standalone manual editor; the generator embeds a separate copy of the template. Preserve third-party notices under `source/editor/zstd/`.

These tests are not a complete security audit or in-game compatibility check.
