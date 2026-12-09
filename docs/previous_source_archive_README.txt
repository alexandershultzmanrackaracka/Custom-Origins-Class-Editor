CUSTOM ORIGINS — recovered source archive
Core 0.33 / Gallery Phase 11H / Editor 1.5.5

This is a source archive assembled from the actual saved development ZIPs, not newly reconstructed code.
- source/core: latest core C source, headers, assembly, build instructions, tests.
- source/editor: latest Go catalog builder, HTML/JS template, tests and bundled Zstandard license.
- source/gallery_phase11c: original consolidated gallery C source, headers, shaders, assembly and tests. Historical, NOT identical to the latest release. Intermediate Phase 11D–11F gallery source was not recovered.
- source/patch_gallery_config.py: latest Phase 11H gallery configuration patch.
- source/gallery_patches: Phase 11G patch and its test; exact Phase 11F binary input is in reference/ for reproducibility. Run the two scripts in order to reproduce the public gallery. This is not a source-only rebuild of the gallery.
- ClassEditor.html and CustomOriginsProbe.ini: matching standalone editor and example configuration.
- docs: original release and historical documentation. The existing test logs are historical, not newly run tests.

Gallery reproduction (Python 3; run from the extracted archive root):
python source/gallery_patches/patch_gallery.py reference/Phase11F_CustomOriginsGallery.dll Gallery11G.dll
python source/patch_gallery_config.py Gallery11G.dll CustomOriginsGallery.dll
Both steps were executed when assembling this archive and their output matched the saved release binaries byte-for-byte. No game execution or full fresh compilation was done here.

SHA256 of original gallery Phase 11F: 0cc176eb6ff082672c60574bd91182d1dc40d0b6ec58faf22b9bf83249eb2485
SHA256 of Phase 11G: c54931f85ce043408cd98bff04cba07ab3686196b37a48852143b44f4b059725
SHA256 of release Phase 11H: ece1c428440896b2bcf258035f589387b856a714592a8f6b0eba4e473e384c6d

No new project license is assigned. Existing third-party license is preserved.
