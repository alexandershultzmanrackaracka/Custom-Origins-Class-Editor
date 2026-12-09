# Security and reporting

Custom Origins modifies native Elden Ring functions at runtime for character creation, parameter lookup, item initialization and Gallery previews. The DLLs use Windows memory-management and hooking APIs; these can trigger generic antivirus heuristics. This explanation does not establish that a binary is safe.

The reviewed files and hashes are recorded in `SHA256SUMS.txt`. VirusTotal reports supplied by the author on December 9, 2026 showed 3/69 detections for Probe and 7/69 for Gallery. No vendor has confirmed a false positive in the material available here. Do not disable antivirus or bypass platform quarantine. Request independent review from Nexus Mods and the flagging vendors. Report suspected security issues privately through the mod author's contact route; include version, SHA-256, vendor result and reproduction details without posting personal information or saves.

The current source archive does not provide full source-to-binary verification of Gallery. Probe code was rebuilt and compared; Gallery was reproduced using an older binary input. These are provenance checks, not independent malware analysis. No compiled files are included in this source repository.
