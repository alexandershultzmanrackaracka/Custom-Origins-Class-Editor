Custom Origins - Phase 11G roster key compatibility (test build)

Close Elden Ring. Back up your existing DLLs and INI. Replace CustomOriginsGallery.dll only if already running core v0.32. The included CustomOriginsProbe.dll is the unchanged v0.32 from the previous release. Retain your existing CustomOriginsProbe.ini in the same folder as both DLLs. Do not install the old 32-class test INI. Keep the three gallery menu flags set to 0; for Cool Mage alone use VisibleOrigins=1 and Slot00=0.

Diagnosis: the core log reports READY hooks=35/35; the gallery log reports nativeRow=2000 followed by 'SKIPPED: unexpected descriptor key slot=0'. Disassembly shows the range check reads a 64-bit quantity even though the game uses a 32-bit row ID followed by padding. Nonzero high bits can reject an otherwise valid ID. The synthetic descriptor collision check also compares all 64 bits.

Fix: two byte changes in the known Phase 11F Gallery DLL narrow the ID load and collision comparison to 32 bits. Existing range, identity, duplicate, pointer and row checks remain in place; the full native descriptors are still copied unmodified. The renderer, camera, input and core DLL are unchanged. The internal log still identifies the gallery as Phase 11F because its version strings were not changed.

Validation: 1,258 synthetic input cases executed against the actual original and patched x86-64 comparison instructions; old failure reproduced for nonzero padding and corrected range/equality behavior confirmed for valid and invalid IDs. Binary diff exactly two bytes. This is a targeted binary patch, not a full rebuild or in-game test. Complete roster behavior, title re-entry, and game/modpack compatibility need in-game testing.

Expected gallery log for a one-class roster: ROSTER verified native descriptors=1; ROSTER synthetic descriptors=0; ROSTER active classes=1. Test with a fresh character in the modpack and then vanilla. If the roster still fails, provide both new logs. Use only offline/private modded sessions.

Patch and verification scripts are included for reproducibility. The test uses a Linux x86-64 environment with executable memory and requires the original Phase 11F DLL saved as original_gallery.dll. No game executable or regulation changes are included.
