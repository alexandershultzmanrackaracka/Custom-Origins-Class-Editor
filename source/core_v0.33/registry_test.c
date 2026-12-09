#include <stdint.h>
#include <string.h>
#include <assert.h>
#include <stdio.h>
typedef uint8_t U8; typedef uint16_t U16; typedef uint32_t U32; typedef uint64_t U64; typedef int64_t I64; typedef uint16_t WCHAR;
#define MAX_ORIGINS 32
#define NATIVE_ORIGINS 12
#define ROW_BYTES 320
#define cp memcpy
#define read32(p) (*(const U32*)(p))
#define __declspec(x)
static U32 visibleCount=3,configValid=1,enablePersistent=1,enableStats=1,configuredIds[32];
typedef struct {const WCHAR* key; U16 offset; U8 width; int min,max;} FieldDef;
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
static U32 persistentValid[MAX_ORIGINS*3]; static U64 validatedNative[MAX_ORIGINS*3]; static U32 persistentNotice[MAX_ORIGINS*3]; static U32 slotById[MAX_ORIGINS];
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

int main(void){
configuredIds[0]=9;validStats[0]=1;
values[0][0]=91;masks[0][0]|=1ULL<<0;
values[0][1]=20;masks[0][0]|=1ULL<<1;
values[0][2]=15;masks[0][0]|=1ULL<<2;
values[0][3]=50;masks[0][0]|=1ULL<<3;
values[0][4]=30;masks[0][0]|=1ULL<<4;
values[0][5]=14;masks[0][0]|=1ULL<<5;
values[0][6]=8;masks[0][0]|=1ULL<<6;
values[0][7]=25;masks[0][0]|=1ULL<<7;
values[0][8]=8;masks[0][0]|=1ULL<<8;
values[0][9]=18080000;masks[0][0]|=1ULL<<9;
values[0][10]=-1;masks[0][0]|=1ULL<<10;
values[0][11]=32080000;masks[0][0]|=1ULL<<11;
values[0][12]=34000000;masks[0][0]|=1ULL<<12;
values[0][13]=270000;masks[0][0]|=1ULL<<13;
values[0][14]=270100;masks[0][0]|=1ULL<<14;
values[0][15]=270200;masks[0][0]|=1ULL<<15;
values[0][16]=270300;masks[0][0]|=1ULL<<16;
values[0][17]=6600;masks[0][0]|=1ULL<<17;
values[0][18]=6900;masks[0][0]|=1ULL<<18;
values[0][19]=-1;masks[0][0]|=1ULL<<19;
values[0][20]=-1;masks[0][0]|=1ULL<<20;
values[0][21]=-1;masks[0][0]|=1ULL<<21;
values[0][22]=-1;masks[0][0]|=1ULL<<22;
values[0][23]=-1;masks[0][0]|=1ULL<<23;
values[0][24]=-1;masks[0][0]|=1ULL<<24;
values[0][25]=-1;masks[0][0]|=1ULL<<25;
values[0][26]=-1;masks[0][0]|=1ULL<<26;
values[0][27]=-1;masks[0][0]|=1ULL<<27;
configuredIds[1]=14;validStats[1]=1;
values[1][0]=42;masks[1][0]|=1ULL<<0;
values[1][1]=18;masks[1][0]|=1ULL<<1;
values[1][2]=18;masks[1][0]|=1ULL<<2;
values[1][3]=15;masks[1][0]|=1ULL<<3;
values[1][4]=12;masks[1][0]|=1ULL<<4;
values[1][5]=16;masks[1][0]|=1ULL<<5;
values[1][6]=27;masks[1][0]|=1ULL<<6;
values[1][7]=7;masks[1][0]|=1ULL<<7;
values[1][8]=8;masks[1][0]|=1ULL<<8;
values[1][9]=2180000;masks[1][0]|=1ULL<<9;
values[1][10]=-1;masks[1][0]|=1ULL<<10;
values[1][11]=31190000;masks[1][0]|=1ULL<<11;
values[1][12]=33170000;masks[1][0]|=1ULL<<12;
values[1][13]=980000;masks[1][0]|=1ULL<<13;
values[1][14]=980100;masks[1][0]|=1ULL<<14;
values[1][15]=980200;masks[1][0]|=1ULL<<15;
values[1][16]=980300;masks[1][0]|=1ULL<<16;
values[1][17]=4000;masks[1][0]|=1ULL<<17;
values[1][18]=4070;masks[1][0]|=1ULL<<18;
values[1][19]=4440;masks[1][0]|=1ULL<<19;
values[1][20]=4010;masks[1][0]|=1ULL<<20;
values[1][21]=-1;masks[1][0]|=1ULL<<21;
values[1][22]=-1;masks[1][0]|=1ULL<<22;
values[1][23]=-1;masks[1][0]|=1ULL<<23;
values[1][24]=-1;masks[1][0]|=1ULL<<24;
values[1][25]=-1;masks[1][0]|=1ULL<<25;
values[1][26]=-1;masks[1][0]|=1ULL<<26;
values[1][27]=-1;masks[1][0]|=1ULL<<27;
values[1][28]=-1;masks[1][0]|=1ULL<<28;
values[1][29]=-1;masks[1][0]|=1ULL<<29;
values[1][30]=-1;masks[1][0]|=1ULL<<30;
values[1][31]=-1;masks[1][0]|=1ULL<<31;
values[1][32]=-1;masks[1][0]|=1ULL<<32;
values[1][33]=-1;masks[1][0]|=1ULL<<33;
values[1][34]=0;masks[1][0]|=1ULL<<34;
values[1][35]=0;masks[1][0]|=1ULL<<35;
values[1][36]=0;masks[1][0]|=1ULL<<36;
values[1][37]=0;masks[1][0]|=1ULL<<37;
values[1][38]=1700;masks[1][0]|=1ULL<<38;
values[1][39]=8;masks[1][0]|=1ULL<<39;
values[1][40]=-1;masks[1][0]|=1ULL<<40;
values[1][41]=0;masks[1][0]|=1ULL<<41;
values[1][42]=-1;masks[1][0]|=1ULL<<42;
values[1][43]=0;masks[1][0]|=1ULL<<43;
values[1][44]=-1;masks[1][0]|=1ULL<<44;
values[1][45]=0;masks[1][0]|=1ULL<<45;
values[1][46]=-1;masks[1][0]|=1ULL<<46;
values[1][47]=0;masks[1][0]|=1ULL<<47;
values[1][48]=-1;masks[1][0]|=1ULL<<48;
values[1][49]=0;masks[1][0]|=1ULL<<49;
values[1][50]=-1;masks[1][0]|=1ULL<<50;
values[1][51]=0;masks[1][0]|=1ULL<<51;
values[1][52]=-1;masks[1][0]|=1ULL<<52;
values[1][53]=0;masks[1][0]|=1ULL<<53;
values[1][54]=-1;masks[1][0]|=1ULL<<54;
values[1][55]=0;masks[1][0]|=1ULL<<55;
values[1][56]=-1;masks[1][0]|=1ULL<<56;
values[1][57]=0;masks[1][0]|=1ULL<<57;
values[1][58]=-1;masks[1][0]|=1ULL<<58;
values[1][59]=0;masks[1][0]|=1ULL<<59;
values[1][60]=-1;masks[1][0]|=1ULL<<60;
values[1][61]=0;masks[1][0]|=1ULL<<61;
values[1][62]=-1;masks[1][0]|=1ULL<<62;
values[1][63]=0;masks[1][0]|=1ULL<<63;
values[1][64]=-1;masks[1][1]|=1ULL<<0;
values[1][65]=0;masks[1][1]|=1ULL<<1;
values[1][66]=-1;masks[1][1]|=1ULL<<2;
values[1][67]=0;masks[1][1]|=1ULL<<3;
values[1][68]=-1;masks[1][1]|=1ULL<<4;
values[1][69]=0;masks[1][1]|=1ULL<<5;
values[1][70]=0;masks[1][1]|=1ULL<<6;
values[1][71]=5;masks[1][1]|=1ULL<<7;
values[1][72]=10030;masks[1][1]|=1ULL<<8;
values[1][73]=3;masks[1][1]|=1ULL<<9;
values[1][74]=232000;masks[1][1]|=1ULL<<10;
values[1][75]=1;masks[1][1]|=1ULL<<11;
values[1][76]=20720;masks[1][1]|=1ULL<<12;
values[1][77]=10;masks[1][1]|=1ULL<<13;
values[1][78]=2120;masks[1][1]|=1ULL<<14;
values[1][79]=3;masks[1][1]|=1ULL<<15;
values[1][80]=10010;masks[1][1]|=1ULL<<16;
values[1][81]=1;masks[1][1]|=1ULL<<17;
configuredIds[2]=15;validStats[2]=1;
values[2][0]=60;masks[2][0]|=1ULL<<0;
values[2][1]=22;masks[2][0]|=1ULL<<1;
values[2][2]=15;masks[2][0]|=1ULL<<2;
values[2][3]=35;masks[2][0]|=1ULL<<3;
values[2][4]=22;masks[2][0]|=1ULL<<4;
values[2][5]=14;masks[2][0]|=1ULL<<5;
values[2][6]=9;masks[2][0]|=1ULL<<6;
values[2][7]=14;masks[2][0]|=1ULL<<7;
values[2][8]=8;masks[2][0]|=1ULL<<8;
values[2][9]=3080000;masks[2][0]|=1ULL<<9;
values[2][10]=-1;masks[2][0]|=1ULL<<10;
values[2][11]=31030000;masks[2][0]|=1ULL<<11;
values[2][12]=34000000;masks[2][0]|=1ULL<<12;
values[2][13]=200000;masks[2][0]|=1ULL<<13;
values[2][14]=200100;masks[2][0]|=1ULL<<14;
values[2][15]=200200;masks[2][0]|=1ULL<<15;
values[2][16]=200300;masks[2][0]|=1ULL<<16;
values[2][17]=6000;masks[2][0]|=1ULL<<17;
values[2][18]=6010;masks[2][0]|=1ULL<<18;
values[2][19]=6421;masks[2][0]|=1ULL<<19;
values[2][20]=-1;masks[2][0]|=1ULL<<20;
values[2][21]=-1;masks[2][0]|=1ULL<<21;
values[2][22]=-1;masks[2][0]|=1ULL<<22;
values[2][23]=-1;masks[2][0]|=1ULL<<23;
values[2][24]=-1;masks[2][0]|=1ULL<<24;
values[2][25]=-1;masks[2][0]|=1ULL<<25;
values[2][26]=-1;masks[2][0]|=1ULL<<26;
values[2][27]=-1;masks[2][0]|=1ULL<<27;
values[2][28]=-1;masks[2][0]|=1ULL<<28;
values[2][29]=-1;masks[2][0]|=1ULL<<29;
values[2][30]=-1;masks[2][0]|=1ULL<<30;
values[2][31]=-1;masks[2][0]|=1ULL<<31;
values[2][32]=-1;masks[2][0]|=1ULL<<32;
values[2][33]=-1;masks[2][0]|=1ULL<<33;
values[2][34]=0;masks[2][0]|=1ULL<<34;
values[2][35]=0;masks[2][0]|=1ULL<<35;
values[2][36]=0;masks[2][0]|=1ULL<<36;
values[2][37]=0;masks[2][0]|=1ULL<<37;
values[2][38]=900;masks[2][0]|=1ULL<<38;
values[2][39]=5;masks[2][0]|=1ULL<<39;
values[2][40]=-1;masks[2][0]|=1ULL<<40;
values[2][41]=0;masks[2][0]|=1ULL<<41;
values[2][42]=-1;masks[2][0]|=1ULL<<42;
values[2][43]=0;masks[2][0]|=1ULL<<43;
values[2][44]=-1;masks[2][0]|=1ULL<<44;
values[2][45]=0;masks[2][0]|=1ULL<<45;
values[2][46]=-1;masks[2][0]|=1ULL<<46;
values[2][47]=0;masks[2][0]|=1ULL<<47;
values[2][48]=-1;masks[2][0]|=1ULL<<48;
values[2][49]=0;masks[2][0]|=1ULL<<49;
values[2][50]=-1;masks[2][0]|=1ULL<<50;
values[2][51]=0;masks[2][0]|=1ULL<<51;
values[2][52]=-1;masks[2][0]|=1ULL<<52;
values[2][53]=0;masks[2][0]|=1ULL<<53;
values[2][54]=-1;masks[2][0]|=1ULL<<54;
values[2][55]=0;masks[2][0]|=1ULL<<55;
values[2][56]=-1;masks[2][0]|=1ULL<<56;
values[2][57]=0;masks[2][0]|=1ULL<<57;
values[2][58]=-1;masks[2][0]|=1ULL<<58;
values[2][59]=0;masks[2][0]|=1ULL<<59;
values[2][60]=-1;masks[2][0]|=1ULL<<60;
values[2][61]=0;masks[2][0]|=1ULL<<61;
values[2][62]=-1;masks[2][0]|=1ULL<<62;
values[2][63]=0;masks[2][0]|=1ULL<<63;
values[2][64]=-1;masks[2][1]|=1ULL<<0;
values[2][65]=0;masks[2][1]|=1ULL<<1;
values[2][66]=-1;masks[2][1]|=1ULL<<2;
values[2][67]=0;masks[2][1]|=1ULL<<3;
values[2][68]=-1;masks[2][1]|=1ULL<<4;
values[2][69]=0;masks[2][1]|=1ULL<<5;
values[2][70]=0;masks[2][1]|=1ULL<<6;
values[2][71]=3;masks[2][1]|=1ULL<<7;
values[2][72]=10030;masks[2][1]|=1ULL<<8;
values[2][73]=1;masks[2][1]|=1ULL<<9;
values[2][74]=20720;masks[2][1]|=1ULL<<10;
values[2][75]=15;masks[2][1]|=1ULL<<11;
values[2][76]=2000000;masks[2][1]|=1ULL<<12;
values[2][77]=1;masks[2][1]|=1ULL<<13;
values[2][78]=660000;masks[2][1]|=1ULL<<14;
values[2][79]=1;masks[2][1]|=1ULL<<15;
values[2][80]=1000;masks[2][1]|=1ULL<<16;
values[2][81]=1;masks[2][1]|=1ULL<<17;
values[2][84]=1;masks[2][1]|=1ULL<<20;
values[2][85]=2;masks[2][1]|=1ULL<<21;
values[2][86]=3;masks[2][1]|=1ULL<<22;
for(U32 i=0;i<3;i++)prepare_inventory(i);prepare_persistent();
U32 n=0;for(U32 i=0;i<96;i++)n+=persistentValid[i];assert(n==9);
for(U32 slot=0;slot<3;slot++){U32 cls=configuredIds[slot];assert(slotById[cls]==slot);assert(inventoryValid[slot]);for(U32 k=0;k<3;k++){U32 ix=k==0?cls:32+2*cls+k-1;assert(persistentValid[ix]);U16 lv;cp(&lv,persistentRows[ix]+0xc0,2);assert(lv==values[slot][0]);for(U32 j=0;j<8;j++)assert(persistentRows[ix][0xc2+j]==values[slot][j+1]);for(U32 j=0;j<16;j++)assert(read32(persistentRows[ix]+fields[38+j*2].offset)!=10030);}}
assert(inventoryIds[1][0]==10030&&inventoryQty[1][0]==3);assert(inventoryIds[2][0]==10030&&inventoryQty[2][0]==1);for(U32 i=0;i<5;i++)assert(inventoryQty[1][i]>0);
/* Fill all ten item slots in a disposable test row: memory plan must not overwrite any. */
for(U32 i=0;i<10;i++){U32 j=38+2*i;values[1][j]=1700;values[1][j+1]=i+1;masks[1][j/64]|=1ULL<<(j%64);masks[1][(j+1)/64]|=1ULL<<((j+1)%64);}build_row(1,14);for(U32 i=0;i<10;i++){U32 j=38+2*i;assert(read32(persistentRows[14]+fields[j].offset)==1700);assert(persistentRows[14][fields[j+1].offset]==i+1);}
/* MemorySlots alone reserves an independent list entry. */
memset(masks[3],0,sizeof masks[3]);masks[3][1]=1ULL<<7;values[3][71]=6;prepare_inventory(3);assert(inventoryValid[3]&&inventoryIds[3][0]==10030&&inventoryQty[3][0]==4);
/* Full list with incompatible memory request is invalid. */
for(U32 k=0;k<5;k++){U32 j=72+2*k;values[3][j]=1700+k;values[3][j+1]=1;masks[3][1]|=(1ULL<<(j-64))|(1ULL<<(j+1-64));}prepare_inventory(3);assert(!inventoryValid[3]&&memoryPlan[3]==2);
assert(inventoryType[2][2]==INV_WEAPON&&inventoryIds[2][2]==2000000);assert(inventoryType[2][3]==INV_ARMOR&&inventoryIds[2][3]==660000);assert(inventoryType[2][4]==INV_TALISMAN&&inventoryIds[2][4]==1000);
values[2][77]=2;prepare_inventory(2);assert(!inventoryValid[2]);values[2][77]=1;prepare_inventory(2);assert(inventoryValid[2]);
/* Same raw ID in different item categories is permitted. */
memset(masks[4],0,sizeof masks[4]);masks[4][1]=(1ULL<<(72-64))|(1ULL<<(74-64))|(1ULL<<(83-64));values[4][72]=1000;values[4][74]=1000;values[4][83]=INV_TALISMAN;prepare_inventory(4);assert(inventoryValid[4]);values[4][83]=INV_GOODS;prepare_inventory(4);assert(!inventoryValid[4]);
/* All IDs, all 96 rows; use independent attributes and permuted slot mapping. */
memset(masks,0,sizeof masks);memset(persistentValid,0,sizeof persistentValid);visibleCount=32;
for(U32 slot=0;slot<32;slot++){U32 cls=(slot+9)%32;configuredIds[slot]=cls;validStats[slot]=1;masks[slot][0]=0x1ff;values[slot][0]=cls+1;values[slot][1]=10+cls;for(U32 j=2;j<9;j++)values[slot][j]=10;prepare_inventory(slot);}
prepare_persistent();for(U32 cls=0;cls<32;cls++){U32 slot=(cls+23)%32;assert(slotById[cls]==slot);for(U32 k=0;k<3;k++){U32 ix=k?32+2*cls+k-1:cls;assert(persistentValid[ix]);assert(persistentRows[ix][0xc2]==10+cls);U16 lv;cp(&lv,persistentRows[ix]+0xc0,2);assert(lv==cls+1);}}puts("PASS all 32 unique ID mappings and 96 parameter variants");
puts("PASS registry and inventory plan: 3 active, 9 rows, all 10 quick slots preserved, memory allocation and full-list rejection");return 0;}
