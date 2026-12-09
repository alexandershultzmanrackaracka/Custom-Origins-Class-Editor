# Verification — December 9, 2026

Source recovered from `CustomOrigins_Source_Editor155.zip` and `CustomOrigins_Phase11I_Performance_Test.zip`, with historical Gallery archives checked for missing source. The uploaded DLLs match `CustomOrigins_CoreOnly_Performance_Test.zip` exactly. That package retains working Gallery 11H, not experimental 11I Gallery.

## Fresh checks

- Probe Windows x64 cross-compile/link: PASS (LLVM 17.0.0). File size 95744 bytes; original SHA-256 `5976455961eff44ab36bd10ba48055935367c7deba91b2abcb691f4678913d5f`. Fresh build SHA-256 `9812c862366ab9f4dc02343d013ea980a54c630c7ccd613262f154ee84457013`. Only 3 bytes differ, all within 4-byte PE COFF timestamp at file offset 0x80. All other bytes match exactly.
- Probe compatibility, live-row and registry fixture tests: PASS.
- Gallery 11G/11H patch chain from the saved Phase 11F input: PASS, byte-for-byte matches uploaded Gallery `ece1c428440896b2bcf258035f589387b856a714592a8f6b0eba4e473e384c6d`. Phase 11D–11F runtime packages did not contain Gallery C source; this is not a source-only rebuild.
- Historical Gallery selection/reset tests: PASS. Layout integration test not run because its game asset fixture was not available.
- Editor targeted Go tests: PASS; Windows x64 cross-compilation: PASS. HTML Node test: PASS. Unfiltered `go test ./...` fails due to duplicate `main` declarations in recovered source. Explicit build/test lists work.
- No game runtime test, Windows execution, full malware audit or vendor verdict was performed. No compiler security setting or game hook was changed for this source package.

Historical logs in this directory are retained as records of earlier development, not current test results.
