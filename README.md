# Custom Origins — Elden Ring

Custom Origins by ImAlexander is a native character-creation mod for Elden Ring. It supports configurable starting origins, equipment, attributes, spells, inventory, and live character previews. Use only in offline or private modded sessions.

## Source status

| Component | Snapshot | Verification |
|---|---|---|
| Probe | Core 0.34-test | Rebuilt from recovered C source; all bytes except the PE linker timestamp match the submitted DLL. |
| Gallery | Phase 11H | Reproduced byte-for-byte from the archived Phase 11F DLL and the recovered 11G/11H patches. Full source-only rebuild is not currently possible. |
| Gallery historical source | Phase 11C | Original recovered C, assembly, headers and tests; not identical to 11H. |
| Editor | 1.5.5 | Recovered Go and HTML/JavaScript source; Windows x64 cross-build and targeted tests passed. |

The two reviewed DLLs are identified in [SHA256SUMS.txt](SHA256SUMS.txt). They are not included in this source-only repository. The Phase 11I experimental Gallery patch is retained for historical review only; it is not the uploaded working Gallery. The intermediate Gallery 11D–11F C source was not recovered. Do not describe this repository as a complete source-only rebuild of both DLLs.

## Repository layout

- `source/core/`: exact recovered Core 0.34-test source, assembly, headers, native tests and build commands.
- `source/core_v0.33/`: previous Core release source for comparison.
- `source/gallery_phase11c/`: historical Gallery implementation including embedded shader data and layout code.
- `source/gallery_patches/` and `source/patch_gallery_config.py`: recovered Gallery release patch history.
- `source/editor/`: Go catalog builder, HTML template and test suite.
- `ClassEditor.html`: standalone editor without a populated game asset catalog.
- `CustomOriginsProbe.ini`: original source package example configuration.
- `docs/`: release notes, provenance, and verification results.

See [BUILD.md](BUILD.md), [SECURITY.md](SECURITY.md) and [docs/VERIFICATION.md](docs/VERIFICATION.md).

## Distribution and licensing

No new project-wide license has been selected. Existing third-party notices (including the Go-derived Zstandard code license) are retained. Review the provenance and redistribution rights of upstream code, game-derived shader/layout/parameter data and archive key tables before public publication. This project is unofficial and not affiliated with FromSoftware or Bandai Namco. No standalone game archives, game executables, Oodle DLLs, pre-extracted icon catalog or personal save files are included. Users should generate game catalogs locally from their own installation.
