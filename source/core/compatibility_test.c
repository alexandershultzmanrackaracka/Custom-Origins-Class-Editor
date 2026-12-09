#include <assert.h>
#include <stdio.h>
typedef unsigned int U32;
#define N_SITES 37
static U32 verboseDiagnostics=0;
/* Leave native confirmation and its legacy auto-confirm fallback to Seamless.
   The normal direct_base body-type task does not use either hook. */
static U32 seamlessCompatibility=0;
static U32 forceSeamlessCompatibility=0;
/* The gallery owns the neighboring lifecycle entry at 0x8A8150.
   Legacy auto-confirm is unnecessary when the native class menu is retained. */
static U32 reserveLegacyMenuHooks=0;
static int active_site(U32 i){
 if((seamlessCompatibility||reserveLegacyMenuHooks)&&(i==30||i==31))return 0;
 if(verboseDiagnostics)return 1;
 switch(i){case 2:case 3:case 4:case 6:case 7:case 8:case 9:
 case 17:case 18:case 19:case 20:case 21:case 24:case 25:case 26:
 case 27:case 28:case 29:case 34:return 0;default:return 1;}
}
static U32 active_count(void){U32 n=0;for(U32 i=0;i<N_SITES;i++)n+=active_site(i);return n;}
int main(void){
 for(U32 v=0;v<2;v++)for(U32 c=0;c<2;c++)for(U32 g=0;g<2;g++){
 verboseDiagnostics=v;seamlessCompatibility=c;reserveLegacyMenuHooks=g;
 assert(active_count()==(v?37:18)-((c||g)?2:0));
 assert(active_site(30)==!(c||g)&&active_site(31)==!(c||g));
 for(U32 i=0;i<N_SITES;i++)if(i!=30&&i!=31){int before=active_site(i);seamlessCompatibility=0;reserveLegacyMenuHooks=0;assert(before==active_site(i));seamlessCompatibility=c;reserveLegacyMenuHooks=g;}
 assert(active_site(0)&&active_site(1)&&active_site(5)&&active_site(10)&&active_site(11)&&active_site(13)&&active_site(14)&&active_site(15)&&active_site(16)&&active_site(32)&&active_site(33)&&(active_site(34)==v)&&active_site(35)&&active_site(36));
 }
 puts("PASS: eight mode combinations; gallery 16/35, standalone legacy 18/37, Seamless 16/35; all required identity/equipment hooks retained");return 0;
}
