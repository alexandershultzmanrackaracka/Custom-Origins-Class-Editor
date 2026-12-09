CUSTOM ORIGINS — Phase 11I Performance Test
Core 0.34-test / Gallery 11H scoped GFX patch

INSTALL: Close Elden Ring. Back up the two existing DLLs and your save.
Replace only CustomOriginsProbe.dll and CustomOriginsGallery.dll in your
existing Custom Origins folder. Keep your INI, editor and ME3 entries.
Do not add duplicate native entries. Use your normal offline modded session.

Core: removed the observation-only baseline/Rebirth audit hook from release
mode (16 rather than 17 hooks in the normal gallery configuration); original
native baseline function and persistent parameter replacements remain intact.
Diagnostic builds retain the audit but stop reading after 64 records.
Idle log worker polls every 1000 ms instead of 250 ms; active drain interval
remains 250 ms. Functional hooks, configuration and item injection unchanged.

Gallery: exact Phase 11H binary patched in four verified instruction ranges.
The constructor and parser use the existing filename matcher to skip content
scans for unrelated movies. Named target is 04_200_chrmake_basechrselect.gfx
(or .gfx.dcx or .swf, as accepted by the original filename matcher).
Named assets retain the previous structural/anchor and parser checks.
Removed the two debug counters and verbose GFX paths in the release build.
This intentionally drops the old content-only fallback for renamed or unnamed
movies. Standard archive path was confirmed by the previous gallery log.
Other rendering, lifecycle, roster and hook code is untouched. This is an
experimental binary patch because complete Phase 11H gallery source was not
available; the included script requires the exact original SHA-256.

VALIDATION: core cross-compiled and linked as Windows x64 PE DLL; compatibility,
live-row and registry tests passed (host-side). Gallery branch targets checked
against original and patched disassembly. No live game, performance, or Windows
runtime testing here. No claim that either DLL caused the stutter.

TEST: Compare same route on same character, same profile, and same FPS cap.
Test the updated core with original gallery first, then the updated gallery
with original core, then both if desired. Fully restart between swaps.
Confirm existing origin name, New Game roster, 3D previews, final creation,
Rebirth and Seamless compatibility before treating this as a release.
If a regression occurs, restore original DLLs. Expected core log: 0.34-test,
READY hooks=16/16. Gallery still reports previous phase label.
