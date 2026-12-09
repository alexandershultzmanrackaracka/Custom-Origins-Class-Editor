#include <stdint.h>
#include <string.h>
#include <assert.h>
#include <stdio.h>
#include <wchar.h>
typedef uint8_t U8; typedef uint16_t U16; typedef uint32_t U32; typedef uint64_t U64; typedef int64_t I64; typedef wchar_t WCHAR;
#define MAX_ORIGINS 32
#define NATIVE_ORIGINS 12
#define ROW_BYTES 320
#define cp memcpy
#define same(a,b,n) (!memcmp(a,b,n))
#define __declspec(x)
static U32 visibleCount=1,configValid=1,enablePersistent=1,enableStats=1,configuredIds[32];
static U32 read32(const void*p){U32 v;memcpy(&v,p,4);return v;}
static int safe_read(U64 a,void*out,U64 n){if(!a)return 0;memcpy(out,(void*)a,n);return 1;}
typedef struct { const WCHAR* key; U16 offset; U8 width; int min,max; } FieldDef;
static const FieldDef fields[]={
 {L"Level",0xc0,2,1,713}, {L"Vigor",0xc2,1,1,99}, {L"Mind",0xc3,1,1,99}, {L"Endurance",0xc4,1,1,99}, {L"Strength",0xc5,1,1,99}, {L"Dexterity",0xc6,1,1,99}, {L"Intelligence",0xc7,1,1,99}, {L"Faith",0xc8,1,1,99}, {L"Arcane",0xc9,1,1,99},
 {L"RightHand1",0x10,4,-1,999999999}, {L"RightHand2",0x14,4,-1,999999999}, {L"LeftHand1",0x18,4,-1,999999999}, {L"LeftHand2",0x1c,4,-1,999999999}, {L"Head",0x20,4,-1,999999999}, {L"Chest",0x24,4,-1,999999999}, {L"Arms",0x28,4,-1,999999999}, {L"Legs",0x2c,4,-1,999999999},
 {L"Spell1",0x60,4,-1,999999}, {L"Spell2",0x64,4,-1,999999}, {L"Spell3",0x68,4,-1,999999}, {L"Spell4",0x6c,4,-1,999999}, {L"Spell5",0x70,4,-1,999999}, {L"Spell6",0x74,4,-1,999999}, {L"Spell7",0x78,4,-1,999999}, {L"Talisman1",0x40,4,-1,999999}, {L"Talisman2",0x44,4,-1,999999}, {L"Talisman3",0x48,4,-1,999999}, {L"Talisman4",0x4c,4,-1,999999},
 {L"RightHand3",0x108,4,-1,999999999}, {L"LeftHand3",0x10c,4,-1,999999999},
 {L"Arrow1",0x30,4,-1,999999999}, {L"Arrow2",0x38,4,-1,999999999}, {L"Bolt1",0x34,4,-1,999999999}, {L"Bolt2",0x3c,4,-1,999999999},
 {L"Arrow1Quantity",0xb2,2,0,999}, {L"Arrow2Quantity",0xb6,2,0,999}, {L"Bolt1Quantity",0xb4,2,0,999}, {L"Bolt2Quantity",0xb8,2,0,999},
 {L"Item1",0x7c,4,-1,268435454}, {L"Item1Quantity",0xcc,1,0,99},
 {L"Item2",0x80,4,-1,268435454}, {L"Item2Quantity",0xcd,1,0,99},
 {L"Item3",0x84,4,-1,268435454}, {L"Item3Quantity",0xce,1,0,99},
 {L"Item4",0x88,4,-1,268435454}, {L"Item4Quantity",0xcf,1,0,99},
 {L"Item5",0x8c,4,-1,268435454}, {L"Item5Quantity",0xd0,1,0,99},
 {L"Item6",0x90,4,-1,268435454}, {L"Item6Quantity",0xd1,1,0,99},
 {L"Item7",0x94,4,-1,268435454}, {L"Item7Quantity",0xd2,1,0,99},
 {L"Item8",0x98,4,-1,268435454}, {L"Item8Quantity",0xd3,1,0,99},
 {L"Item9",0x9c,4,-1,268435454}, {L"Item9Quantity",0xd4,1,0,99},
 {L"Item10",0xa0,4,-1,268435454}, {L"Item10Quantity",0xd5,1,0,99},
 {L"Pouch1",0x114,4,-1,268435454}, {L"Pouch1Quantity",0x12c,1,0,99},
 {L"Pouch2",0x118,4,-1,268435454}, {L"Pouch2Quantity",0x12d,1,0,99},
 {L"Pouch3",0x11c,4,-1,268435454}, {L"Pouch3Quantity",0x12e,1,0,99},
 {L"Pouch4",0x120,4,-1,268435454}, {L"Pouch4Quantity",0x12f,1,0,99},
 {L"Pouch5",0x124,4,-1,268435454}, {L"Pouch5Quantity",0x130,1,0,99},
 {L"Pouch6",0x128,4,-1,268435454}, {L"Pouch6Quantity",0x131,1,0,99},
 {L"StartingRunes",0x0c,4,0,10000000}, {L"MemorySlots",0xffff,0,2,10},
 {L"Inventory1",0xffff,0,-1,268435454}, {L"Inventory1Quantity",0xffff,0,0,999},
 {L"Inventory2",0xffff,0,-1,268435454}, {L"Inventory2Quantity",0xffff,0,0,999},
 {L"Inventory3",0xffff,0,-1,268435454}, {L"Inventory3Quantity",0xffff,0,0,999},
 {L"Inventory4",0xffff,0,-1,268435454}, {L"Inventory4Quantity",0xffff,0,0,999},
 {L"Inventory5",0xffff,0,-1,268435454}, {L"Inventory5Quantity",0xffff,0,0,999},
 {L"Inventory1Type",0xfffe,0,0,3}, {L"Inventory2Type",0xfffe,0,0,3}, {L"Inventory3Type",0xfffe,0,0,3}, {L"Inventory4Type",0xfffe,0,0,3}, {L"Inventory5Type",0xfffe,0,0,3}
};
#define NF (sizeof(fields)/sizeof(fields[0]))
_Static_assert(NF==87 && NF<=128,"field mask capacity");
enum { RUNES_FIELD=70, MEMORY_FIELD=71, INVENTORY_FIELD=72, INVENTORY_TYPE_FIELD=82 };
enum { INV_GOODS=0, INV_WEAPON=1, INV_ARMOR=2, INV_TALISMAN=3 };
static U32 memoryPlan[MAX_ORIGINS]; /* 1 = planned, 2 = injection list full or inconsistent */
static U32 inventoryIds[MAX_ORIGINS][5], inventoryQty[MAX_ORIGINS][5], inventoryType[MAX_ORIGINS][5], inventoryValid[MAX_ORIGINS];
static U32 injectionAttempted, injectionHelpersReady;
static int values[MAX_ORIGINS][NF]; static U64 masks[MAX_ORIGINS][2]; static U32 validStats[MAX_ORIGINS];
__declspec(align(16)) static U8 customChara[MAX_ORIGINS][ROW_BYTES];
static U64 sourceHash[MAX_ORIGINS]; static U32 cloneReady[MAX_ORIGINS],notice[MAX_ORIGINS];
static U64 hashrow(const U8*p){U64 h=14695981039346656037ULL;for(U32 i=0;i<ROW_BYTES;i++){h^=p[i];h*=1099511628211ULL;}return h;}
/* Fingerprints derived from the exact supplied regulation, matched to the runtime capture. */
static const U64 nativeHash[12]={0x69c11b9fac8e2f1dULL,0x3818c09c9a12f429ULL,0x1c56e0bd0dcf1200ULL,0x9bb282113819f706ULL,0xddd1434d447b7d74ULL,0x7973d971e8425ad5ULL,0xeb9117915739a7a6ULL,0xba7a53afeb12dbccULL,0xa6d874451f69162fULL,0xfb83468b8f6a9b62ULL,0x009585592e5a6075ULL,0xffe023c017c443bdULL};
#include "origin_templates.h"
__declspec(align(16)) static U8 persistentRows[MAX_ORIGINS*3][ROW_BYTES];
static U32 persistentValid[MAX_ORIGINS*3]; static U64 validatedNative[MAX_ORIGINS*3];
/* Publish one immutable live-regulation clone per validated native row. */
__declspec(align(16)) static U8 liveRows[MAX_ORIGINS*3][ROW_BYTES];
static U8 liveSource[MAX_ORIGINS*3][ROW_BYTES];
static U32 liveState[MAX_ORIGINS*3]; /* 0=uninitialized, 1=building, 2=legacy, 3=live */ static U32 persistentNotice[MAX_ORIGINS*3]; static U32 slotById[MAX_ORIGINS];
static void apply_configured_fields(U32 slot,U8* dst){
 for(U32 j=0;j<NF;j++)if(masks[slot][j/64]&(1ULL<<(j%64))){
  if(j>=MEMORY_FIELD)continue; /* semantic setting, never a byte offset */
  U32 v=(U32)values[slot][j];cp(dst+fields[j].offset,&v,fields[j].width);
  switch(fields[j].offset){case 0x10:dst[0xe8]=0;break;case 0x14:dst[0xe9]=0;break;case 0x108:dst[0xea]=0;break;case 0x18:dst[0xeb]=0;break;case 0x1c:dst[0xec]=0;break;case 0x10c:dst[0xed]=0;break;}
 }
 /* Native goods IDs and quantities. Only normalize explicitly configured slots.
    An ID with no quantity defaults to one; -1 or zero quantity clears the slot.
    Preserve unconfigured template items (including Memory of Grace). */
 for(U32 i=0;i<16;i++){
  U32 j=38+i*2; U32 idset=(masks[slot][j/64]>>(j%64))&1u;
  U32 qset=(masks[slot][(j+1)/64]>>((j+1)%64))&1u;
  if(!idset&&!qset)continue;
  U16 o=fields[j].offset,q=fields[j+1].offset;
  if(idset&&!qset)dst[q]=read32(dst+o)==0xffffffffu?0:1;
  if(read32(dst+o)==0xffffffffu||dst[q]==0){U32 empty=0xffffffffu;cp(dst+o,&empty,4);dst[q]=0;}
 }
 /* Memory Stones are inventory-only. Explicit or inherited stone entries
    are removed from equipped item/pouch slots; the independent injection plan
    supplies the requested amount. Other goods remain unchanged. */
 for(U32 i=0;i<16;i++){U32 j=38+i*2;if(read32(dst+fields[j].offset)==10030u){U32 empty=0xffffffffu;cp(dst+fields[j].offset,&empty,4);dst[fields[j+1].offset]=0;}}
 /* Empty ammo never carries a nonzero quantity inherited from its base. */
 const U16 ao[4]={0x30,0x38,0x34,0x3c},qo[4]={0xb2,0xb6,0xb4,0xb8};
 for(U32 i=0;i<4;i++)if(read32(dst+ao[i])==0xffffffffu){dst[qo[i]]=0;dst[qo[i]+1]=0;}
}
static int field_set(U32 slot,U32 j){return (masks[slot][j/64]>>(j%64))&1u;}
static void prepare_inventory(U32 slot){
 U32 stone=5,freeSlot=5,valid=1;
 for(U32 i=0;i<5;i++){
  U32 j=INVENTORY_FIELD+i*2;int id=field_set(slot,j)?values[slot][j]:-1;
  U32 qty=field_set(slot,j+1)?(U32)values[slot][j+1]:1;
  U32 type=field_set(slot,INVENTORY_TYPE_FIELD+i)?(U32)values[slot][INVENTORY_TYPE_FIELD+i]:INV_GOODS;
  inventoryType[slot][i]=type;
  if(id<0||!qty){inventoryIds[slot][i]=0xffffffffu;inventoryQty[slot][i]=0;if(freeSlot==5)freeSlot=i;continue;}
  inventoryIds[slot][i]=(U32)id;inventoryQty[slot][i]=qty;
  if(type>INV_TALISMAN||(type!=INV_GOODS&&qty!=1))valid=0;
  for(U32 k=0;k<i;k++)if(inventoryQty[slot][k]&&inventoryIds[slot][k]==(U32)id&&inventoryType[slot][k]==type)valid=0;
  if(type==INV_GOODS&&id==10030){stone=i;if(qty>8)valid=0;}
 }
 /* A legacy equipped Memory Stone is deliberately not auto-migrated: use
    InventoryN=10030 or MemorySlots. Reject other duplicate stone declarations. */
 if(field_set(slot,MEMORY_FIELD)){
  U32 need=(U32)values[slot][MEMORY_FIELD]-2;
  if(stone<5){if(inventoryQty[slot][stone]!=need)valid=0;}
  else if(need){if(freeSlot==5)valid=0;else{inventoryIds[slot][freeSlot]=10030;inventoryQty[slot][freeSlot]=need;inventoryType[slot][freeSlot]=INV_GOODS;}}
  memoryPlan[slot]=valid?1:2;
 }
 inventoryValid[slot]=valid;
}
static const U8* template_for(U32 ix){
 U32 cls=ix<MAX_ORIGINS?ix:(ix-MAX_ORIGINS)/2;
 U32 donor=cls<NATIVE_ORIGINS?cls:9;
 return originTemplates[ix<MAX_ORIGINS?donor:NATIVE_ORIGINS+donor*2+(ix-MAX_ORIGINS)%2];
}
static void build_row(U32 slot,U32 ix){
 cp(persistentRows[ix],template_for(ix),ROW_BYTES);
 apply_configured_fields(slot,persistentRows[ix]);
 if(ix>=MAX_ORIGINS && configuredIds[slot]>=NATIVE_ORIGINS){U32 id=3100+ix-MAX_ORIGINS;cp(persistentRows[ix]+0xa4,&id,4);}
}
static void prepare_persistent(void){
 for(U32 i=0;i<MAX_ORIGINS;i++)slotById[i]=0xffffffffu;
 if(!configValid||!enablePersistent||!enableStats)return;
 for(U32 slot=0;slot<visibleCount;slot++){
  U32 cls=configuredIds[slot];slotById[cls]=slot;
  if(!validStats[slot]||!(masks[slot][0]||masks[slot][1]))continue;
  U32 ix[3]={cls,MAX_ORIGINS+cls*2,MAX_ORIGINS+1+cls*2};
  for(U32 k=0;k<3;k++){
   U32 r=ix[k];build_row(slot,r);
   U32 sum=0;for(U32 j=0;j<8;j++)sum+=persistentRows[r][0xc2+j];U16 lv;cp(&lv,persistentRows[r]+0xc0,2);
   if(sum==(U32)lv+79)persistentValid[r]=1;
  }
  if(!persistentValid[ix[0]]||!persistentValid[ix[1]]||!persistentValid[ix[2]]){for(U32 k=0;k<3;k++)persistentValid[ix[k]]=0;validStats[slot]=0;}
 }
}
static U32 row_index(U32 row){if(row>=3000&&row<3000+MAX_ORIGINS)return row-3000;if(row>=3100&&row<3100+MAX_ORIGINS*2)return MAX_ORIGINS+row-3100;return 0xffffffffu;}
/* The executable and accessor signatures are still checked at startup.
   Accept only configured player-origin IDs returned by the CharaInitParam accessor,
   with expected row identity, sane native stat layout and equipment field ranges.
   Preserve all unconfigured bytes from the active regulation. */
static int valid_origin_layout(const U8* sample,U32 row){
 U16 lv;cp(&lv,sample+0xc0,2);U32 sum=0;
 if(lv<1||lv>713)return 0;
 for(U32 j=0;j<8;j++){U32 v=sample[0xc2+j];if(v<1||v>99)return 0;sum+=v;}
 if(sum!=(U32)lv+79)return 0;
 if(read32(sample+0xa4)!=(row>=3100?row:0xffffffffu))return 0;
 for(U32 j=9;j<28;j++){U32 v=read32(sample+fields[j].offset);if(v!=0xffffffffu&&v>(U32)fields[j].max)return 0;}
 return 1;
}
static const U8* resolved_origin_row(U32 ix){
 return __atomic_load_n(&liveState[ix],__ATOMIC_ACQUIRE)==3?liveRows[ix]:persistentRows[ix];
}
static int prepare_native_row(U32 ix,U32 slot,U32 row,U64 native){
 U32 state=__atomic_load_n(&liveState[ix],__ATOMIC_ACQUIRE);
 if(state>=2&&__atomic_load_n(&validatedNative[ix],__ATOMIC_ACQUIRE)==native)return 1;
 U8 sample[ROW_BYTES];if(!safe_read(native,sample,ROW_BYTES))return 0;
 if(state>=2){
  if(!same(sample,liveSource[ix],ROW_BYTES))return 0; /* never mutate a published borrowed row */
  __atomic_store_n(&validatedNative[ix],native,__ATOMIC_RELEASE);return 1;
 }
 U32 expected=0;
 if(!__atomic_compare_exchange_n(&liveState[ix],&expected,1,0,__ATOMIC_ACQ_REL,__ATOMIC_ACQUIRE)){
  /* Another thread may be preparing this row. Bounded wait; no partial data exposed. */
  for(U32 n=0;n<4096&&__atomic_load_n(&liveState[ix],__ATOMIC_ACQUIRE)==1;n++)__asm__ volatile("pause");
  state=__atomic_load_n(&liveState[ix],__ATOMIC_ACQUIRE);
  return state>=2&&same(sample,liveSource[ix],ROW_BYTES);
 }
 U32 cls=ix<MAX_ORIGINS?ix:(ix-MAX_ORIGINS)/2;
 int exact=same(sample,template_for(ix),ROW_BYTES);
 if(!exact){
  if(cls>=NATIVE_ORIGINS||!valid_origin_layout(sample,row)){__atomic_store_n(&liveState[ix],0,__ATOMIC_RELEASE);return 0;}
  cp(liveRows[ix],sample,ROW_BYTES);apply_configured_fields(slot,liveRows[ix]);
  if(!valid_origin_layout(liveRows[ix],row)){__atomic_store_n(&liveState[ix],0,__ATOMIC_RELEASE);return 0;}
 }
 cp(liveSource[ix],sample,ROW_BYTES);
 __atomic_store_n(&validatedNative[ix],native,__ATOMIC_RELEASE);
 __atomic_store_n(&liveState[ix],exact?2:3,__ATOMIC_RELEASE);
 return 1;
}
int main(void){
 validStats[0]=1;
values[0][0]=16; masks[0][0]|=1ULL<<0;
values[0][1]=12; masks[0][0]|=1ULL<<1;
values[0][2]=15; masks[0][0]|=1ULL<<2;
values[0][3]=13; masks[0][0]|=1ULL<<3;
values[0][4]=9; masks[0][0]|=1ULL<<4;
values[0][5]=10; masks[0][0]|=1ULL<<5;
values[0][6]=18; masks[0][0]|=1ULL<<6;
values[0][7]=9; masks[0][0]|=1ULL<<7;
values[0][8]=9; masks[0][0]|=1ULL<<8;
values[0][9]=33200012; masks[0][0]|=1ULL<<9;
values[0][10]=31101100; masks[0][0]|=1ULL<<10;
values[0][11]=-1; masks[0][0]|=1ULL<<11;
values[0][12]=-1; masks[0][0]|=1ULL<<12;
values[0][13]=630000; masks[0][0]|=1ULL<<13;
values[0][14]=630100; masks[0][0]|=1ULL<<14;
values[0][15]=630200; masks[0][0]|=1ULL<<15;
values[0][16]=630300; masks[0][0]|=1ULL<<16;
values[0][17]=4440; masks[0][0]|=1ULL<<17;
values[0][18]=4300; masks[0][0]|=1ULL<<18;
values[0][19]=-1; masks[0][0]|=1ULL<<19;
values[0][20]=-1; masks[0][0]|=1ULL<<20;
values[0][21]=-1; masks[0][0]|=1ULL<<21;
values[0][22]=-1; masks[0][0]|=1ULL<<22;
values[0][23]=-1; masks[0][0]|=1ULL<<23;
values[0][24]=3000; masks[0][0]|=1ULL<<24;
values[0][25]=-1; masks[0][0]|=1ULL<<25;
values[0][26]=-1; masks[0][0]|=1ULL<<26;
values[0][27]=-1; masks[0][0]|=1ULL<<27;
values[0][28]=-1; masks[0][0]|=1ULL<<28;
values[0][29]=-1; masks[0][0]|=1ULL<<29;
values[0][30]=50000000; masks[0][0]|=1ULL<<30;
values[0][31]=-1; masks[0][0]|=1ULL<<31;
values[0][32]=-1; masks[0][0]|=1ULL<<32;
values[0][33]=-1; masks[0][0]|=1ULL<<33;
values[0][34]=10; masks[0][0]|=1ULL<<34;
values[0][35]=0; masks[0][0]|=1ULL<<35;
values[0][36]=0; masks[0][0]|=1ULL<<36;
values[0][37]=0; masks[0][0]|=1ULL<<37;
values[0][38]=-1; masks[0][0]|=1ULL<<38;
values[0][39]=0; masks[0][0]|=1ULL<<39;
values[0][40]=-1; masks[0][0]|=1ULL<<40;
values[0][41]=0; masks[0][0]|=1ULL<<41;
values[0][42]=-1; masks[0][0]|=1ULL<<42;
values[0][43]=0; masks[0][0]|=1ULL<<43;
values[0][44]=-1; masks[0][0]|=1ULL<<44;
values[0][45]=0; masks[0][0]|=1ULL<<45;
values[0][46]=1290; masks[0][0]|=1ULL<<46;
values[0][47]=3; masks[0][0]|=1ULL<<47;
values[0][48]=-1; masks[0][0]|=1ULL<<48;
values[0][49]=0; masks[0][0]|=1ULL<<49;
values[0][50]=-1; masks[0][0]|=1ULL<<50;
values[0][51]=0; masks[0][0]|=1ULL<<51;
values[0][52]=-1; masks[0][0]|=1ULL<<52;
values[0][53]=0; masks[0][0]|=1ULL<<53;
values[0][54]=-1; masks[0][0]|=1ULL<<54;
values[0][55]=0; masks[0][0]|=1ULL<<55;
values[0][56]=-1; masks[0][0]|=1ULL<<56;
values[0][57]=0; masks[0][0]|=1ULL<<57;
values[0][58]=-1; masks[0][0]|=1ULL<<58;
values[0][59]=0; masks[0][0]|=1ULL<<59;
values[0][60]=-1; masks[0][0]|=1ULL<<60;
values[0][61]=0; masks[0][0]|=1ULL<<61;
values[0][62]=-1; masks[0][0]|=1ULL<<62;
values[0][63]=0; masks[0][0]|=1ULL<<63;
values[0][64]=-1; masks[0][1]|=1ULL<<0;
values[0][65]=0; masks[0][1]|=1ULL<<1;
values[0][66]=-1; masks[0][1]|=1ULL<<2;
values[0][67]=0; masks[0][1]|=1ULL<<3;
values[0][68]=-1; masks[0][1]|=1ULL<<4;
values[0][69]=0; masks[0][1]|=1ULL<<5;
values[0][70]=0; masks[0][1]|=1ULL<<6;
values[0][71]=3; masks[0][1]|=1ULL<<7;
values[0][72]=3070000; masks[0][1]|=1ULL<<8;
values[0][73]=1; masks[0][1]|=1ULL<<9;
values[0][74]=-1; masks[0][1]|=1ULL<<10;
values[0][75]=0; masks[0][1]|=1ULL<<11;
values[0][76]=-1; masks[0][1]|=1ULL<<12;
values[0][77]=0; masks[0][1]|=1ULL<<13;
values[0][78]=-1; masks[0][1]|=1ULL<<14;
values[0][79]=0; masks[0][1]|=1ULL<<15;
values[0][80]=-1; masks[0][1]|=1ULL<<16;
values[0][81]=0; masks[0][1]|=1ULL<<17;
values[0][82]=0; masks[0][1]|=1ULL<<18;
values[0][83]=0; masks[0][1]|=1ULL<<19;
values[0][84]=0; masks[0][1]|=1ULL<<20;
values[0][85]=0; masks[0][1]|=1ULL<<21;
values[0][86]=0; masks[0][1]|=1ULL<<22;
 prepare_inventory(0);prepare_persistent();assert(persistentValid[0]&&persistentValid[32]&&persistentValid[33]);assert(inventoryValid[0]);assert(inventoryIds[0][0]==3070000&&inventoryQty[0][0]==1);assert(inventoryIds[0][1]==10030&&inventoryQty[0][1]==1);
 for(U32 i=0;i<3;i++){
 U32 ix=i?31+i:0,row=i?3099+i:3000;
 U8 sample[ROW_BYTES],other[ROW_BYTES],before[ROW_BYTES];cp(sample,template_for(ix),ROW_BYTES);
 assert(prepare_native_row(ix,0,row,(U64)sample));assert(resolved_origin_row(ix)==persistentRows[ix]);
 liveState[ix]=0;validatedNative[ix]=0; // separate simulated process
 U32 v=110000;cp(sample+0x20,&v,4);sample[0xdb]^=1;cp(before,sample,ROW_BYTES);
 assert(valid_origin_layout(sample,row));assert(prepare_native_row(ix,0,row,(U64)sample));assert(resolved_origin_row(ix)==liveRows[ix]);
 const U8* r=resolved_origin_row(ix);assert(read32(r+0x20)==630000);assert(read32(r+0x24)==630100);assert(read32(r+0x28)==630200);assert(read32(r+0x2c)==630300);assert(read32(r+0x10)==33200012);assert(read32(r+0x14)==31101100);assert(read32(r+0x40)==3000);assert(read32(r+0x60)==4440);assert(read32(r+0x64)==4300);assert(read32(r+0x8c)==1290&&r[0xd0]==3);assert(r[0xdb]==sample[0xdb]);assert(same(before,sample,ROW_BYTES));assert(prepare_native_row(ix,0,row,(U64)sample));assert(resolved_origin_row(ix)==r);
 cp(other,sample,ROW_BYTES);assert(prepare_native_row(ix,0,row,(U64)other));other[0xc2]=0;assert(prepare_native_row(ix,0,row,(U64)before));assert(!prepare_native_row(ix,0,row,(U64)other));
 liveState[ix]=0;validatedNative[ix]=0;assert(!prepare_native_row(ix,0,row,(U64)other));assert(!liveState[ix]);
 cp(other,sample,ROW_BYTES);v=1234;cp(other+0xa4,&v,4);assert(!prepare_native_row(ix,0,row,(U64)other));
 }
 puts("PASS: exact legacy and altered native rows (base + both variants), all Cool Mage gear/spell/item fields, inventory plan, immutable source, invalid layout rejection");return 0;
}
