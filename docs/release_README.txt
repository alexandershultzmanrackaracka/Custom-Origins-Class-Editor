CUSTOM ORIGINS — Base release / Core 0.33 / Gallery Phase 11H / Editor 1.5.5

INSTALLATION
1. Back up existing saves, configuration and both DLLs. Close the game.
2. Put CustomOriginsProbe.dll, CustomOriginsGallery.dll and CustomOriginsProbe.ini
   together in a directory loaded by your existing Elden Ring mod loader.
   Configure the loader to load both DLLs; no modified regulation or menu files
   are required by Custom Origins itself. Use offline/private modded sessions.
3. The example INI contains one Cool Mage origin. Import your own roster or
   retain your existing compatible INI if preferred. Do not reorder a roster
   used by existing saves unless you intend to change their origin mapping.

EDITOR
Open ClassEditor.html for manual numeric-ID editing and INI import/export.
To obtain a populated named item catalog and icons, drop a ZIP of your effective
regulation and matching game resources onto BuildClassEditor.exe. See
Editor_README.txt. The EXE embeds the same HTML template. Regenerate older HTML
files to remove the randomizer. No game archives or Oodle binaries are distributed here.
The builder may need the trusted local Game folder for Oodle and missing assets.

CONFIGURATION
[General]
SeamlessCompatibility=1
0 = original automatic detection; 1 = original forced compatibility.
Only this public feature toggle is retained. Roster size is automatically
inferred from contiguous sequential Slot00=0 ... Slot31=31 in [Origins].
Supply a matching [OriginNN] section for each slot. Maximum 32, minimum 1.
Public builds disable verbose tracing internally; compact logs may remain.
Rebirth, persistence, custom text/stats and keepsake/commit are enabled;
legacy automatic class selection/body-type menu bypass remains disabled.

RUNTIME BASELINE
Both runtime DLLs are exact copies of the Phase 11H public build. Phase 12A/B
were observation-only variants and are not shipped. The Phase 12B user log
recorded class 31 (32nd origin) and 12032 starting runes as expected at commit.
Native scrolling and three reusable live 3D previews are retained; no new
menu cloning or roster expansion is included. The Phase 12B gallery differs
from this public gallery only by the internal diagnostic-enable byte.

VALIDATION AND LIMITATIONS
Editor 1.5.5 rebuilt for Windows x64. Go unit tests and Node HTML logic tests
passed; 1/2/12/16/32 rosters and both Seamless settings tested, 33 rejected.
External regulation fixture and Windows/Oodle end-to-end tests not run here.
Core signature and host simulation results in source/Core_Tests.log.
The final ZIP has not been launched in the game; save reload and rebirth of
higher-numbered origins remain unverified. Keep backups.
Source includes the core and editor and the gallery configuration patch
script (requires the original Phase 11G gallery; not a complete gallery source).

Version 1.5.5 removes the class randomization feature entirely. Manual creation,
duplication, catalog lookup and INI import/export remain available.
