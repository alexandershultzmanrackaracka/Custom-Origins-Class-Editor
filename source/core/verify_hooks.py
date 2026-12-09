import re,struct,sys
from pathlib import Path
exe=Path(sys.argv[1]).read_bytes()
p=struct.unpack_from('<I',exe,60)[0]
n=struct.unpack_from('<H',exe,p+6)[0]
o=p+24+struct.unpack_from('<H',exe,p+20)[0]
sections=[struct.unpack_from('<8sIIII',exe,o+i*40) for i in range(n)]
def read(rva,length):
 for name,vs,va,rs,ro in sections:
  if va<=rva and rva+length<=va+rs:return exe[ro+rva-va:ro+rva-va+length]
 raise ValueError(hex(rva))
assert struct.unpack_from('<I',exe,p+8)[0]==0x6aabf7e7
assert struct.unpack_from('<I',exe,p+24+56)[0]==0x5dfd600
sites=[(int(r,16),name,bytes(int(x,16) for x in b.split(','))) for r,name,b in re.findall(r'\{(0x[0-9a-fA-F]+),\d+,"([^"]+)",\{([^}]+)\}\}',Path('sites.h').read_text())]
assert len(sites)==37
for r,name,b in sites:assert len(b)==24 and read(r,24)==b,(name,hex(r))
print('PASS 37/37 exact executable signatures and PE build fingerprint')
# Model gallery's 14-byte absolute jump at its lifecycle hook.
patch_rva=0x8a8150
patch=bytes.fromhex('ff2500000000')+struct.pack('<Q',0x123456789abc)
def live(r,length):
 b=bytearray(read(r,length))
 for i in range(length):
  if patch_rva<=r+i<patch_rva+len(patch):b[i]=patch[r+i-patch_rva]
 return bytes(b)
conflicts=[(i,name) for i,(r,name,b) in enumerate(sites) if live(r,24)!=b]
assert conflicts==[(30,'base_native_update')],conflicts
assert all(live(r,24)==b for i,(r,name,b) in enumerate(sites) if i not in (30,31))
print('PASS simulated gallery-first initialization: only legacy site 30 fails; all 35 retained signatures match')
assert sites[30][0]+5+struct.unpack_from('<i',sites[30][2],1)[0]==0x78f4f0
print('PASS original vanilla jump target confirmed; no executable change required')
