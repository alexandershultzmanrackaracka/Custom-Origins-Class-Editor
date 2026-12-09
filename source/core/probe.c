int _fltused=0;
typedef unsigned char U8; typedef unsigned short U16; typedef unsigned int U32; typedef unsigned long long U64; typedef long long I64; typedef int BOOL; typedef void *HANDLE; typedef void *HMODULE; typedef U16 WCHAR;
#define API __declspec(dllimport)
API HMODULE GetModuleHandleW(const WCHAR*); API BOOL GetModuleHandleExW(U32,const WCHAR*,HMODULE*); API U32 GetModuleFileNameW(HMODULE,WCHAR*,U32); API HANDLE CreateThread(void*,U64,U32(*)(void*),void*,U32,U32*); API BOOL CloseHandle(HANDLE); API HANDLE CreateFileW(const WCHAR*,U32,U32,void*,U32,U32,HANDLE); API BOOL WriteFile(HANDLE,const void*,U32,U32*,void*); API BOOL FlushFileBuffers(HANDLE); API void* VirtualAlloc(void*,U64,U32,U32); API BOOL VirtualProtect(void*,U64,U32,U32*); API BOOL VirtualFree(void*,U64,U32); API BOOL FlushInstructionCache(HANDLE,const void*,U64); API HANDLE GetCurrentProcess(void); API U64 GetTickCount64(void); API void Sleep(U32); API U32 GetLastError(void); API BOOL DisableThreadLibraryCalls(HMODULE); API short GetAsyncKeyState(int);
#define CAP 1024
#define MAX_ORIGINS 32
#define NATIVE_ORIGINS 12
#define SYNTH_TEXT 0x70010000u
API U32 GetPrivateProfileStringW(const WCHAR*,const WCHAR*,const WCHAR*,WCHAR*,U32,const WCHAR*);
API U32 GetPrivateProfileIntW(const WCHAR*,const WCHAR*,int,const WCHAR*);
API BOOL WriteProcessMemory(HANDLE,void*,const void*,U64,U64*);
API BOOL ReadProcessMemory(HANDLE,const void*,void*,U64,U64*); API void SetLastError(U32); API U32 GetCurrentThreadId(void);
#define INVALID ((HANDLE)(I64)-1)
typedef struct { U32 rva,len; const char *name; U8 expected[24]; } Site;
#include "sites.h"
#define N_SITES (sizeof(sites)/sizeof(sites[0]))
static volatile U32 site_counts[N_SITES];
/* Only observation-only entry hooks are optional. IDs stay stable for the
   original trampoline dispatch and the functional capture state machine. */
#ifndef CUSTOM_ORIGINS_INTERNAL_DIAGNOSTICS
#define CUSTOM_ORIGINS_INTERNAL_DIAGNOSTICS 0
#endif
static U32 verboseDiagnostics=CUSTOM_ORIGINS_INTERNAL_DIAGNOSTICS;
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
typedef struct { U64 addr; U32 len; U8 bytes[256]; } Snapshot;
typedef struct { volatile U32 ready; U32 id; U64 caller,rcx,rdx,r8,r9,tid,rsp; Snapshot sn[3]; U32 filter_result; } Event;
typedef struct { U64 r11,r10,r9,r8,rdx,rcx,rax,flags,caller; } Frame;
static volatile U32 count; static Event events[CAP]; static U8* base; static HANDLE logh; static U64 started; static HMODULE self;
static WCHAR path[1024]; static U32 visibleCount=0; static U32 configuredIds[MAX_ORIGINS]; static U32 configValid=0; static const U32 expectedValues[12]={0,1,2,3,4,5,7,8,6,9,10,11}; typedef struct { U32 classId,textId; U64 reserved; } OriginRow; static OriginRow customRows[MAX_ORIGINS]; static WCHAR customNames[MAX_ORIGINS][64],customDescriptions[MAX_ORIGINS][256]; static volatile U32 creationThread; static volatile U32 textActive; static U32 enableText; static const WCHAR* (*originalText)(void*,U32); static const WCHAR* (*originalNameLookup)(void*,U32); static const WCHAR* (*originalNameCategory)(void*,U32); static U32 nameLogged[MAX_ORIGINS]; static U32 globalNameLogged[MAX_ORIGINS]; static U32 textLogged[256]; static U32 textLogCount; static char line[2048]; static U32 lp;
static U32 enableSkip,enableHide,enableCommit,enablePersistent,enableRebirthAudit; static volatile U32 newGameThread,commitThread; static U64 sessionPlayer; static volatile U32 autoReady,autoAttempted,autoObserved; static volatile U64 currentBaseMenu;
/* UI-thread-owned state; only the exact class menu's borrowed native movie value. */
static U64 rootValue,rootData,hiddenSince; static U32 visualAttempted,visualHidden,handoffSeen;
static int safe_read(U64 a,void*out,U64 n);
static void reset_visual(void){rootValue=0;rootData=0;hiddenSince=0;visualAttempted=0;visualHidden=0;handoffSeen=0;}

static void cp(void *d,const void *s,U64 n){U8 *a=d;const U8*b=s;for(U64 i=0;i<n;i++)a[i]=b[i];}
static int same(const void *d,const void *s,U64 n){const U8*a=d,*b=s;for(U64 i=0;i<n;i++)if(a[i]!=b[i])return 0;return 1;}
static U32 read32(const void*p){U32 v;cp(&v,p,4);return v;}
static U64 read64(const void*p){U64 v;cp(&v,p,8);return v;}
static void str(const char*s){while(*s&&lp<sizeof(line)-2)line[lp++]=*s++;}
static void hex(U64 v){str("0x");int seen=0;for(int i=60;i>=0;i-=4){U8 d=(v>>i)&15;if(d||seen||!i){seen=1;line[lp++]="0123456789ABCDEF"[d];}}}
static void dec(U64 v){char a[24];int n=0;do{a[n++]='0'+v%10;v/=10;}while(v);while(n)line[lp++]=a[--n];}
static void field(const char*s,U64 v){str(s);hex(v);}
static void emit(void){if(logh!=INVALID){U32 wrote;line[lp++]='\r';line[lp++]='\n';WriteFile(logh,line,lp,&wrote,0);}lp=0;}
static void msg(const char*s){str(s);emit();}
static void flush(void){if(logh!=INVALID)FlushFileBuffers(logh);}
static void openlog(void){U32 n=GetModuleFileNameW(self,path,1024);logh=INVALID;if(n&&n<1024){while(n&&path[n-1]!='\\'&&path[n-1]!='/')n--;const WCHAR name[]=L"CustomOriginsProbe.log";if(n+sizeof(name)/sizeof(WCHAR)<=1024){cp(path+n,name,sizeof(name));logh=CreateFileW(path,0x40000000,1,0,2,0x80,0);}}if(logh==INVALID)logh=CreateFileW(L"CustomOriginsProbe.log",0x40000000,1,0,2,0x80,0);}
static void snapshot(Snapshot*s,U64 a,U32 n){if(a<0x10000ULL||a>0x00007fffffffffffULL||n>256)return;U64 got=0;s->addr=a;BOOL ok=ReadProcessMemory((HANDLE)(I64)-1,(const void*)a,s->bytes,n,&got);s->len=(ok||got)?(U32)got:0;}
static U64 ptr_at(Snapshot*s,U32 off){return s->len>=off+8?read64(s->bytes+off):0;}
/* Redirect the constructor-local non-owning view to a process-lifetime array.
   The original parameter data is not modified. */
static U32 filter_origin(const Frame*f){
 if(!configValid || __atomic_load_n(&newGameThread,__ATOMIC_ACQUIRE)!=GetCurrentThreadId() || !visibleCount || f->r8!=0 || f->caller-(U64)base!=0x8a9fa1)return 0;
 U64 sp=(U64)&f->caller;
 if(f->rcx<sp || f->rcx-sp>0x400 || (f->rcx&7))return 2;
 Snapshot src; src.len=0; snapshot(&src,f->rcx,32);
 if(src.len!=32 || read64(src.bytes)!=(U64)(base+0x2ab3948))return 2; if(read32(src.bytes+8)!=100200)return 0; if(read32(src.bytes+24)!=12)return 2;
 U64 ptr=ptr_at(&src,16); Snapshot rows; rows.len=0; snapshot(&rows,ptr,192);

 if(rows.len!=192)return 2;
 for(U32 i=0;i<12;i++)if(read32(rows.bytes+16*i)!=expectedValues[i] || read32(rows.bytes+16*i+4)!=297130+i || read64(rows.bytes+16*i+8)!=0)return 2;
 U64 wrote=0; U8 view[16]; cp(view,src.bytes+16,16); U64 replacement=(U64)customRows; cp(view,&replacement,8); cp(view+8,&visibleCount,4);
 if(!WriteProcessMemory((HANDLE)(I64)-1,(void*)(f->rcx+16),view,16,&wrote)||wrote!=16){U64 restored=0; WriteProcessMemory((HANDLE)(I64)-1,(void*)(f->rcx+16),src.bytes+16,16,&restored); return 3;}
 return 1;
}
/* The getter returns a borrowed UTF-16 pointer; substitute immutable DLL storage.
   Exact native-name matching is restricted to the experimental creation session.
   We also log the original text for the explicitly observed Origin text IDs. */
static int weq(const WCHAR*a,const WCHAR*b,U32 n){for(U32 i=0;i<n;i++){if(a[i]!=b[i])return 0;if(!a[i])return 1;}return 0;}
static const WCHAR* text_hook(void*ctx,U32 id){
 if(enablePersistent&&enableText&&configValid&&id>=SYNTH_TEXT&&id<SYNTH_TEXT+MAX_ORIGINS){for(U32 i=0;i<visibleCount;i++)if(customRows[i].textId==id&&customDescriptions[i][0])return customDescriptions[i];}
 const WCHAR* native=originalText(ctx,id);
 if(!configValid || !enableText || !native || id<290000 || id>300000)return native;
 if(enablePersistent){for(U32 i=0;i<visibleCount;i++)if(id==customRows[i].textId&&customDescriptions[i][0])return customDescriptions[i];return native;}
 if(__atomic_load_n(&textActive,__ATOMIC_ACQUIRE)!=GetCurrentThreadId())return native;
 U32 err=GetLastError(); WCHAR sample[256]; U32 len=0; U64 got=0;
 // Read a bounded UTF-16 sample; require a terminator within the readable bytes.
 ReadProcessMemory((HANDLE)(I64)-1,native,sample,sizeof(sample),&got);
 U32 units=(U32)(got/2);if(!units){SetLastError(err);return native;}while(len<units && sample[len])len++;if(len==units){SetLastError(err);return native;}
 const WCHAR* result=native; U32 kind=0;
 for(U32 i=0;i<visibleCount;i++){
 const WCHAR* name=configuredIds[i]==0?L"Vagabond":configuredIds[i]==1?L"Warrior":configuredIds[i]==2?L"Hero":0;
 if(name && weq(sample,name,256) && customNames[i][0]){result=customNames[i];kind=1;break;}
 if(id==customRows[i].textId && customDescriptions[i][0] && len>0){result=customDescriptions[i];kind=2;break;}
 }
 if(kind){U32 k=0;for(;k<textLogCount && k<256;k++)if(textLogged[k]==id)break;
 if(k==textLogCount && k<256){textLogged[k]=id;textLogCount++;U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j<CAP){Event*e=&events[j];e->id=11;e->rdx=id;e->r8=kind;e->tid=GetCurrentThreadId();e->sn[0].addr=(U64)native;e->sn[0].len=(len<127?len+1:128)*2;cp(e->sn[0].bytes,sample,e->sn[0].len);__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);}}}
 SetLastError(err);return result;
}
/* Native FMG leaf lookup: the description wrapper also uses this path.
   Only exact origin labels are eligible, and only on the creation UI thread. */
static const WCHAR* name_lookup(void*ctx,U32 id){
 const WCHAR* native=originalNameLookup(ctx,id);
 if(!native||!enableText||!configValid)return native;
 if(enablePersistent){
  /* Alternate callers of the native FMG leaf may bypass the category wrapper.
     Only the exact origin ID AND matching original class label are eligible. */
  U64 caller=(U64)__builtin_return_address(0),rva=caller-(U64)base;
  if(rva==0xd137ef||rva==0xd13807||rva==0xd1381f)return native;
  if((id<297130||id>297141)&&(id<288100||id>288111))return native;
  static const WCHAR* const labels[12]={L"Vagabond",L"Warrior",L"Hero",L"Bandit",L"Astrologer",L"Prophet",L"Confessor",L"Samurai",L"Prisoner",L"Wretch",L"Idus Knight",L"Heavy Knight"};
  U32 err=GetLastError();WCHAR sample[32];U64 got=0;ReadProcessMemory((HANDLE)(I64)-1,native,sample,sizeof(sample),&got);
  for(U32 i=0;i<visibleCount;i++)if(configuredIds[i]<NATIVE_ORIGINS&&customNames[i][0]&&(id==customRows[i].textId||id==288100+configuredIds[i])&&weq(sample,labels[configuredIds[i]],(U32)(got/2))){
    U32 scope=__atomic_load_n(&textActive,__ATOMIC_ACQUIRE)==GetCurrentThreadId()?1:2;
    if(!(__atomic_fetch_or(&globalNameLogged[i],scope,__ATOMIC_RELAXED)&scope)){U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j<CAP){Event*e=&events[j];e->id=33;e->rdx=id;e->r8=i;e->r9=scope;e->caller=caller;e->tid=GetCurrentThreadId();__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);}}
    SetLastError(err);return customNames[i];
  }
  SetLastError(err);return native;
 }
 if(__atomic_load_n(&textActive,__ATOMIC_ACQUIRE)!=GetCurrentThreadId())return native;
 U32 err=GetLastError(); WCHAR sample[9]; U64 got=0;
 ReadProcessMemory((HANDLE)(I64)-1,native,sample,sizeof(sample),&got);
 U32 units=(U32)(got/2); const WCHAR* result=native;
 if(units){U32 len=0;while(len<units&&sample[len])len++;
 if(len<units){for(U32 i=0;i<visibleCount;i++){
 const WCHAR* name=configuredIds[i]==0?L"Vagabond":configuredIds[i]==1?L"Warrior":configuredIds[i]==2?L"Hero":0;
 if(!name||!customNames[i][0]||!weq(sample,name,len+1))continue;
 result=customNames[i];
 if(!nameLogged[i]){nameLogged[i]=1;U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j<CAP){Event*e=&events[j];e->id=16;e->rdx=id;e->r8=i;e->tid=GetCurrentThreadId();e->caller=(U64)__builtin_return_address(0);e->sn[0].addr=(U64)native;e->sn[0].len=(len+1)*2;cp(e->sn[0].bytes,sample,e->sn[0].len);__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);}}
 break;}}}
 SetLastError(err);return result;
}
/* Exact origin name category; native FMG IDs, not general word substitution. */
static const WCHAR* category_name(void*ctx,U32 id){
 if(enablePersistent&&enableText&&configValid&&id>=SYNTH_TEXT&&id<SYNTH_TEXT+MAX_ORIGINS){for(U32 i=0;i<visibleCount;i++)if(customRows[i].textId==id&&customNames[i][0]){
  U32 scope=__atomic_load_n(&textActive,__ATOMIC_ACQUIRE)==GetCurrentThreadId()?1:2;
  if(!(__atomic_fetch_or(&globalNameLogged[i],scope,__ATOMIC_RELAXED)&scope)){
   U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j<CAP){Event*e=&events[j];e->id=33;e->rdx=id;e->r8=i;e->r9=scope;e->caller=(U64)__builtin_return_address(0);e->tid=GetCurrentThreadId();__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);}}
  return customNames[i];}}
 const WCHAR* native=originalNameCategory(ctx,id);
 if(!enablePersistent||!enableText||!configValid||!native)return native;
 if((id<297130||id>297141)&&(id<288100||id>288111))return native;
 U32 err=GetLastError();
 static const WCHAR* const baseNames[12]={L"Vagabond",L"Warrior",L"Hero",L"Bandit",L"Astrologer",L"Prophet",L"Confessor",L"Samurai",L"Prisoner",L"Wretch",L"Idus Knight",L"Heavy Knight"};
 for(U32 i=0;i<visibleCount;i++)if(customNames[i][0]){
  int matches=id==customRows[i].textId;
  if(!matches&&configuredIds[i]<NATIVE_ORIGINS&&id==288100+configuredIds[i]){WCHAR sample[32];U64 got=0;ReadProcessMemory((HANDLE)(I64)-1,native,sample,sizeof(sample),&got);matches=got>=2&&weq(sample,baseNames[configuredIds[i]],(U32)(got/2));}
  if(!matches)continue;
  U32 scope=__atomic_load_n(&textActive,__ATOMIC_ACQUIRE)==GetCurrentThreadId()?1:2;
  if(!(__atomic_fetch_or(&globalNameLogged[i],scope,__ATOMIC_RELAXED)&scope)){
   U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j<CAP){Event*e=&events[j];e->id=33;e->rdx=id;e->r8=i;e->r9=scope;e->caller=(U64)__builtin_return_address(0);e->tid=GetCurrentThreadId();snapshot(&e->sn[0],(U64)native,128);__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);}}
  SetLastError(err);return customNames[i];
 }
 SetLastError(err);return native;
}
static void capture(U32 id,const Frame*f){
 if(id>=N_SITES)return;
 if(id==0||id==12){__atomic_store_n(&textActive,0,__ATOMIC_RELEASE);__atomic_store_n(&currentBaseMenu,0,__ATOMIC_RELEASE);__atomic_store_n(&autoAttempted,0,__ATOMIC_RELEASE);__atomic_store_n(&autoObserved,0,__ATOMIC_RELEASE);reset_visual();}
 U64 c=f->caller-(U64)base;
 if(id==0&&c==0x7e4098){__atomic_store_n(&newGameThread,GetCurrentThreadId(),__ATOMIC_RELEASE);__atomic_store_n(&creationThread,GetCurrentThreadId(),__ATOMIC_RELEASE);__atomic_store_n(&commitThread,0,__ATOMIC_RELEASE);sessionPlayer=0;}
 if(id==12){__atomic_store_n(&newGameThread,0,__ATOMIC_RELEASE);__atomic_store_n(&creationThread,0,__ATOMIC_RELEASE);__atomic_store_n(&commitThread,0,__ATOMIC_RELEASE);sessionPlayer=0;}
 if(id==1&&c==0x7d9cec&&__atomic_load_n(&newGameThread,__ATOMIC_ACQUIRE)==GetCurrentThreadId()){
   U64 manager=0,player=0; U32 err=GetLastError();
   if(safe_read((U64)base+0x3d64fb8,&manager,8)&&manager&&safe_read(manager+8,&player,8)&&player)sessionPlayer=player;
   SetLastError(err);__atomic_store_n(&creationThread,GetCurrentThreadId(),__ATOMIC_RELEASE);__atomic_store_n(&textActive,GetCurrentThreadId(),__ATOMIC_RELEASE);
 }
 if(id==4 && c!=0x8a9f50)return; /* shared source-row function */
 if(id==5 && c!=0x8a9fa1)return;
 if(id==8 && (U32)f->rdx!=10003)return;
 if(id==9 && (U32)f->rcx!=10003)return;
 if(id==10 && c!=0xd37f22)return;
 if(id>=17 && __atomic_load_n(&creationThread,__ATOMIC_ACQUIRE)!=GetCurrentThreadId())return;
 if(id==19 && c!=0x8a38d3)return;
 if(id==20 && c!=0x7e40bc)return;
 if(id>=22 && __atomic_load_n(&textActive,__ATOMIC_ACQUIRE))return;
 if(id==22 && c==0x8a3880){__atomic_store_n(&currentBaseMenu,f->rcx,__ATOMIC_RELEASE);reset_visual();
   if(enableSkip&&enableHide&&configValid&&__atomic_load_n(&autoReady,__ATOMIC_ACQUIRE)){
     U32 err=GetLastError();U64 v=0,data=0;U32 kind=0;U64 a=f->rdx+8;
     if(safe_read(a,&v,8)&&v==(U64)(base+0x2a99bc8)&&safe_read(a+0x20,&kind,4)&&(kind&0x8f)==0x0a&&safe_read(a+0x28,&data,8)&&data){rootValue=a;rootData=data;}
     SetLastError(err);
   }
 }
 if(id==23&&c==0x8a352c&&f->r8==__atomic_load_n(&currentBaseMenu,__ATOMIC_ACQUIRE))handoffSeen=1;
 if(id==31 && f->rcx==__atomic_load_n(&currentBaseMenu,__ATOMIC_ACQUIRE))__atomic_store_n(&autoAttempted,1,__ATOMIC_RELEASE);
 U32 err=GetLastError(); U32 filtered=id==5?filter_origin(f):0; SetLastError(err);
 /* All functional state changes and the list redirect above run in both modes. */
 if(!verboseDiagnostics&&!filtered)return;
 U32 seen=__atomic_fetch_add(&site_counts[id],1,__ATOMIC_RELAXED);if(seen>=80)return;
 U32 i=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(i>=CAP)return;
 Event*e=&events[i];e->id=id;e->caller=f->caller;e->rcx=f->rcx;e->rdx=f->rdx;e->r8=f->r8;e->r9=f->r9;e->rsp=(U64)&f->caller;
 e->filter_result=filtered; e->tid=GetCurrentThreadId();
 if(verboseDiagnostics)switch(id){
 case 2: snapshot(&e->sn[0],f->rcx,64);snapshot(&e->sn[1],f->r8,64);snapshot(&e->sn[2],ptr_at(&e->sn[0],24),96);break;
 case 3: snapshot(&e->sn[0],f->r8,64);snapshot(&e->sn[1],(U64)&f->caller+8,96);break;
 case 4: snapshot(&e->sn[0],f->rcx,32);snapshot(&e->sn[1],ptr_at(&e->sn[0],16),64);break;
 case 5: snapshot(&e->sn[0],f->rcx,32);snapshot(&e->sn[1],ptr_at(&e->sn[0],16)+16*(U32)f->r8,16);break;
 case 17: snapshot(&e->sn[0],f->rcx,64);snapshot(&e->sn[1],ptr_at(&e->sn[0],0),64);snapshot(&e->sn[2],f->rdx,64);break;
 case 18: snapshot(&e->sn[0],f->rcx,64);snapshot(&e->sn[1],f->r8,32);snapshot(&e->sn[2],f->rdx,64);break;
 case 19: snapshot(&e->sn[0],f->rdx,64);snapshot(&e->sn[1],f->r8,64);break;
 case 20: snapshot(&e->sn[0],f->rdx,64);snapshot(&e->sn[1],f->r8,64);snapshot(&e->sn[2],f->r9,64);break;
 case 21: snapshot(&e->sn[0],f->rcx,64);snapshot(&e->sn[1],f->rdx,64);break;
 case 31: snapshot(&e->sn[0],f->rcx,64);snapshot(&e->sn[1],f->rcx+0x1278,40);snapshot(&e->sn[2],f->rcx+0x2300,16);break;
 case 22: snapshot(&e->sn[0],f->rdx,64);snapshot(&e->sn[1],f->r9,64);snapshot(&e->sn[2],(U64)&f->caller+8,64);break;
 case 23: snapshot(&e->sn[0],f->rcx,64);snapshot(&e->sn[1],ptr_at(&e->sn[0],16),64);snapshot(&e->sn[2],f->r8,64);break;
 case 24: snapshot(&e->sn[0],f->rcx,64);snapshot(&e->sn[1],ptr_at(&e->sn[0],16),64);break;
 case 25: case 26: case 27: case 28: case 29:
   snapshot(&e->sn[0],f->rcx,64);snapshot(&e->sn[1],ptr_at(&e->sn[0],8),64);snapshot(&e->sn[2],f->r8,32);break;
 case 6: snapshot(&e->sn[0],f->rdx,40);snapshot(&e->sn[1],ptr_at(&e->sn[0],24),16);snapshot(&e->sn[2],f->rcx,32);break;
 default:break;
 }
 SetLastError(err);__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);
}
/* The three routines use param repository index 23, CharaInitParam.
   These hooks only observe native results. No row or save writes. */
typedef U64 (*ParamFn)(U64,U64,U64,U64);
static ParamFn originalParam[3];
typedef struct { U32 kind, row; U64 caller,ptr; } ParamSeen;
static ParamSeen paramSeen[160]; static U32 paramSeenCount;
static void record_param(U32 kind,U64 caller,U64 rowPtr,U32 rowId,U32 arg){
 if(!verboseDiagnostics)return;
 if(!rowPtr || rowId>100000000 || !__atomic_load_n(&creationThread,__ATOMIC_ACQUIRE) || __atomic_load_n(&creationThread,__ATOMIC_RELAXED)!=GetCurrentThreadId())return;
 U32 err=GetLastError();
 for(U32 i=0;i<paramSeenCount;i++)if(paramSeen[i].kind==kind && paramSeen[i].row==rowId && paramSeen[i].caller==caller && paramSeen[i].ptr==rowPtr){SetLastError(err);return;}
 if(paramSeenCount>=160){SetLastError(err);return;}
 U32 i=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED); if(i>=CAP){SetLastError(err);return;}
 paramSeen[paramSeenCount++]=(ParamSeen){kind,rowId,caller,rowPtr};
 Event *e=&events[i];e->id=13+kind;e->caller=caller;e->tid=GetCurrentThreadId();e->rcx=rowPtr;e->rdx=rowId;e->r8=arg;
 snapshot(&e->sn[0],rowPtr,256);
 __atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);SetLastError(err);
}

#define ROW_BYTES 320
static U32 enableStats;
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
static int parse_field(const WCHAR*sec,const FieldDef*f,int*out){WCHAR b[40];U32 n=GetPrivateProfileStringW(sec,f->key,L"#",b,40,path);if(n==1&&b[0]=='#')return 0;if(!n||n>=39)return -1;if(f->offset==0xfffe){const WCHAR*names[]={L"goods",L"weapon",L"armor",L"talisman",L"shield"};for(U32 t=0;t<5;t++){U32 k=0;while(k<n&&names[t][k]){WCHAR ch=b[k];if(ch>='A'&&ch<='Z')ch+=32;if(ch!=names[t][k])break;k++;}if(k==n&&!names[t][k]){*out=t==4?INV_WEAPON:t;return 1;}}}U32 i=0;int neg=0;if(b[i]=='-'){neg=1;i++;}if(i==n)return -1;I64 x=0;for(;i<n;i++){if(b[i]<'0'||b[i]>'9')return -1;x=x*10+(b[i]-'0');if(x>999999999)return -1;}if(neg)x=-x;if(x<f->min||x>f->max)return -1;*out=(int)x;return 1;}
/* Raw EquipParamWeapon IDs (including affinity/reinforcement suffixes). Explicit hand
   overrides always select the native weapon table rather than custom-weapon rows. */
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
static void load_stats(void){enableStats=1;if(!enableStats||!configValid)return;for(U32 i=0;i<visibleCount;i++){WCHAR section[9]=L"Origin00";section[6]='0'+i/10;section[7]='0'+i%10;validStats[i]=configuredIds[i]<MAX_ORIGINS;for(U32 j=0;j<NF;j++){int r=parse_field(section,&fields[j],&values[i][j]);if(r<0)validStats[i]=0;else if(r>0)masks[i][j/64]|=1ULL<<(j%64);}}}
static void note_stats(U32 slot,U32 row,U64 caller,U32 status,U64 ptr){U32 flag=1u<<status;if(__atomic_fetch_or(&notice[slot],flag,__ATOMIC_RELAXED)&flag)return;U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j>=CAP)return;Event*e=&events[j];e->id=14;e->caller=caller;e->tid=GetCurrentThreadId();e->rcx=ptr;e->rdx=row;e->r8=slot;e->filter_result=10+status;if(ptr&&verboseDiagnostics)snapshot(&e->sn[0],ptr,256);__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);}
static int current_player_matches(U32 row){
 U64 manager=0,player=0; U8 cls=255;
 return sessionPlayer&&safe_read((U64)base+0x3d64fb8,&manager,8)&&manager&&safe_read(manager+8,&player,8)&&player==sessionPlayer&&safe_read(player+0xbf,&cls,1)&&cls<MAX_ORIGINS&&row==3000u+cls;
}
static void override_preview(U64 caller,U64 output,U64 native,U32 row,U32 arg){
 if(!enableStats||!configValid||!native||row!=arg||row<3000||row>3011)return;
 U64 rva=caller-(U64)base;U32 status=1;
 if(__atomic_load_n(&newGameThread,__ATOMIC_ACQUIRE)!=GetCurrentThreadId())return;
 if(rva==0x78ab8c){if(!enableCommit||__atomic_load_n(&textActive,__ATOMIC_ACQUIRE)!=GetCurrentThreadId()||!current_player_matches(row))return;status=5;}
 else if(rva==0x25768a){if(!enableCommit||__atomic_load_n(&commitThread,__ATOMIC_ACQUIRE)!=GetCurrentThreadId()||!current_player_matches(row))return;status=6;}
 else if(rva!=0x788609&&rva!=0x8B6FC6&&rva!=0x8A4CDB)return;
 U32 slot=0;while(slot<visibleCount&&configuredIds[slot]!=row-3000)slot++;if(slot==visibleCount||!(masks[slot][0]||masks[slot][1]))return;
 if(!validStats[slot]){note_stats(slot,row,caller,2,native);return;}
 U8 sample[ROW_BYTES];U64 got=0;if(!ReadProcessMemory((HANDLE)(I64)-1,(void*)native,sample,ROW_BYTES,&got)||got!=ROW_BYTES){note_stats(slot,row,caller,3,0);return;}
 U64 hash=hashrow(sample);if(hash!=nativeHash[row-3000]){note_stats(slot,row,caller,3,native);return;}
 if(!cloneReady[slot]){cp(customChara[slot],sample,ROW_BYTES);apply_configured_fields(slot,customChara[slot]);U32 sum=0;for(U32 j=0;j<8;j++)sum+=customChara[slot][0xc2+j];U16 lv;cp(&lv,customChara[slot]+0xc0,2);if(sum!=(U32)lv+79){validStats[slot]=0;note_stats(slot,row,caller,2,native);return;}sourceHash[slot]=hash;cloneReady[slot]=1;}
 if(sourceHash[slot]!=hash)return;U64 replacement=(U64)customChara[slot];U64 wrote=0;
 if(WriteProcessMemory((HANDLE)(I64)-1,(void*)(output+8),&replacement,8,&wrote)&&wrote==8)note_stats(slot,row,caller,status,replacement);else {U64 restore=0;WriteProcessMemory((HANDLE)(I64)-1,(void*)(output+8),&native,8,&restore);note_stats(slot,row,caller,4,native);}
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
static U64 persistent_row(U32 row,U64 native,U64 caller,U32 kind){
 U32 ix=row_index(row);if(ix>=MAX_ORIGINS*3||!persistentValid[ix]||!native)return native;
 U32 cls=ix<MAX_ORIGINS?ix:(ix-MAX_ORIGINS)/2,slot=slotById[cls];
 if(!prepare_native_row(ix,slot,row,native)){
  if(!(__atomic_fetch_or(&persistentNotice[ix],1u,__ATOMIC_RELAXED)&1u))note_stats(slot,row,caller,3,native);return native;
 }
 U64 replacement=(U64)resolved_origin_row(ix);
 U32 scope=__atomic_load_n(&newGameThread,__ATOMIC_ACQUIRE)==GetCurrentThreadId()?0:1;
 U32 flag=1u<<(1+kind+3*scope);
 if(!(__atomic_fetch_or(&persistentNotice[ix],flag,__ATOMIC_RELAXED)&flag)){
  U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j<CAP){Event*e=&events[j];e->id=13+kind;e->caller=caller;e->tid=GetCurrentThreadId();e->rcx=replacement;e->rdx=row;e->r8=slot;e->r9=scope;e->rsp=__atomic_load_n(&liveState[ix],__ATOMIC_ACQUIRE)==3?1:0;e->filter_result=17;if(verboseDiagnostics)snapshot(&e->sn[0],e->rcx,256);__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);}
 }
 return replacement;
}
static U64 param_call(U32 kind,U64 caller,U64 a,U64 b,U64 c,U64 d){
 if(enablePersistent&&enableStats&&configValid&&a&&kind!=2){
  U32 row=kind==0?read32((void*)a):(U32)b,ix=row_index(row);
  if(ix<MAX_ORIGINS*3&&persistentValid[ix]){
   U32 cls=ix<MAX_ORIGINS?ix:(ix-MAX_ORIGINS)/2;
   if(cls>=NATIVE_ORIGINS){
    if(kind==0){U64 nativeName=originalParam[kind](a,b,c,d);return nativeName?nativeName:(U64)customNames[slotById[cls]];}
    U64 nativeRet=originalParam[kind](a,b,c,d);if(read64((void*)(a+8)))return nativeRet;
    U64 ptr=(U64)persistentRows[ix];U32 scope=__atomic_load_n(&newGameThread,__ATOMIC_ACQUIRE)==GetCurrentThreadId()?0:1;
    U32 flag=1u<<(1+kind+3*scope);
    if(!(__atomic_fetch_or(&persistentNotice[ix],flag,__ATOMIC_RELAXED)&flag)){
     U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j<CAP){Event*e=&events[j];e->id=13+kind;e->caller=caller;e->tid=GetCurrentThreadId();e->rcx=ptr;e->rdx=row;e->r8=slotById[cls];e->r9=scope;e->filter_result=17;if(verboseDiagnostics)snapshot(&e->sn[0],ptr,256);__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);}}
    cp((void*)a,&row,4);cp((void*)(a+8),&ptr,8);return nativeRet;
   }
  }
 }
 U64 ret=originalParam[kind](a,b,c,d); U32 err=GetLastError();
 int creation=__atomic_load_n(&creationThread,__ATOMIC_ACQUIRE)==GetCurrentThreadId();
 if(enablePersistent&&enableStats&&configValid){
   /* Each accessor has already read its valid ID argument or written the
      caller-owned 16-byte output handle. Do not scan unrelated parameter rows. */
   if(a&&(kind!=1||row_index((U32)b)<MAX_ORIGINS*3)){
    U32 row=read32((void*)a);
    if(kind==0){/* Native row-name accessor: not a parameter data pointer. */}
    else if(kind!=1||row==(U32)b){U64 native=read64((void*)(a+8));if(creation)record_param(kind,caller,native,row,(U32)b);
      U64 replacement=persistent_row(row,native,caller,kind);if(replacement!=native)cp((void*)(a+8),&replacement,8);
    }
   }
 }else if(creation){
   Snapshot out;out.len=0;snapshot(&out,a,kind==0?4:16);
   if(kind==0&&out.len==4)record_param(kind,caller,ret,read32(out.bytes),read32(out.bytes));
   else if(kind!=0&&out.len==16){U64 native=read64(out.bytes+8);U32 row=read32(out.bytes);record_param(kind,caller,native,row,(U32)b);if(kind==1)override_preview(caller,a,native,row,(U32)b);}
 }
 SetLastError(err);return ret;
}
/* Status uses 7C9310 -> D37C40(100200), then scans the view by saved class ID.
   Constructor still uses its proven first-row filter; other lists untouched. */
static ParamFn originalList,originalGate;
static U64 origin_list(U64 a,U64 b,U64 c,U64 d){
 U64 caller=(U64)__builtin_return_address(0);U64 ret=originalList(a,b,c,d);
 if(enablePersistent&&configValid&&a&&b==100200&&caller-(U64)base!=0xd37f22){
  U8 view[32];OriginRow native[12];
  if(safe_read(a,view,32)&&read64(view)==(U64)(base+0x2ab3948)&&read32(view+8)==100200&&read32(view+24)==12&&safe_read(read64(view+16),native,sizeof(native))){
   U32 ok=1;for(U32 i=0;i<12;i++)if(native[i].classId!=expectedValues[i]||native[i].textId!=297130+i||native[i].reserved)ok=0;
   if(ok){U64 ptr=(U64)customRows;cp((void*)(a+16),&ptr,8);cp((void*)(a+24),&visibleCount,4);}
  }
 }
 return ret;
}
static U64 origin_gate(U64 a,U64 b,U64 c,U64 d){
 U64 caller=(U64)__builtin_return_address(0),rva=caller-(U64)base;
 if(configValid&&a&&b&&(rva==0x8a9fb8||rva==0x8aa014)){
  U64 ptr=0;if(safe_read(a+16,&ptr,8)&&ptr>=(U64)customRows&&ptr<(U64)(customRows+visibleCount)&&!((ptr-(U64)customRows)%sizeof(OriginRow))){
   U32 none=0xffffffffu;cp((void*)b,&none,4);return b;
  }
 }
 return originalGate(a,b,c,d);
}
static U64 chara_direct(U64 a,U64 b,U64 c,U64 d){return param_call(0,(U64)__builtin_return_address(0),a,b,c,d);}
static U64 chara_id(U64 a,U64 b,U64 c,U64 d){return param_call(1,(U64)__builtin_return_address(0),a,b,c,d);}
static U64 chara_index(U64 a,U64 b,U64 c,U64 d){return param_call(2,(U64)__builtin_return_address(0),a,b,c,d);}

/* Native baseline getter: saved class byte -> row 3000+ID -> ten DWORDs.
   The existing persistent accessor supplies the custom row. This wrapper only
   audits the real native output, never modifies the player or caller buffer. */
static ParamFn originalBaseline;
static volatile U32 baselineAudits;
static void baseline_vector(const U8* row,U32 out[10]){
 U16 level;cp(&level,row+0xc0,2);out[0]=level;
 const U8 offsets[9]={0xc2,0xc4,0xc3,0xc5,0xc6,0xcb,0xc7,0xc8,0xc9};
 for(U32 i=0;i<9;i++)out[i+1]=row[offsets[i]];
}
static U64 audit_baseline(U64 a,U64 b,U64 c,U64 d){
 U64 caller=(U64)__builtin_return_address(0);
 U64 ret=originalBaseline(a,b,c,d);U32 err=GetLastError();
 if(enableRebirthAudit&&__atomic_load_n(&baselineAudits,__ATOMIC_RELAXED)<64&&enablePersistent&&configValid&&enableStats&&b&&ret==b){
  U64 mgr=0,player=0;U8 cls=255;U32 actual[10],expected[10];
  if(safe_read((U64)base+0x3d64fb8,&mgr,8)&&mgr&&safe_read(mgr+8,&player,8)&&player&&safe_read(player+0xbf,&cls,1)&&cls<MAX_ORIGINS&&persistentValid[cls]&&safe_read(b,actual,sizeof(actual))){
   baseline_vector(resolved_origin_row(cls),expected);
   U32 serial=__atomic_fetch_add(&baselineAudits,1,__ATOMIC_RELAXED);
   if(serial<64){U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j<CAP){
    Event*e=&events[j];e->id=34;e->caller=caller;e->tid=GetCurrentThreadId();e->rcx=player;e->rdx=cls;e->r8=slotById[cls];e->r9=same(actual,expected,sizeof(actual));
    cp(e->sn[0].bytes,actual,sizeof(actual));e->sn[0].len=sizeof(actual);
    cp(e->sn[1].bytes,expected,sizeof(expected));e->sn[1].len=sizeof(expected);
    __atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);
   }}
  }
 }
 SetLastError(err);return ret;
}

/* Native final initialization is called by 9AA8A0; the nested 257590
   reload is allowed only within this synchronous call on the same thread. */
/* Native inventory-only add. Replicate the existing 25A060 goods constructor
   / 246480 inventory-add / 683780 destructor, omitting any equip calls.
   Called before native spell setup, only from the final New Game commit. */
static const struct {U32 rva;U8 bytes[24];} injectionChecks[]={{0xd3cca0,{0x40,0x57,0x48,0x83,0xec,0x40,0x48,0xc7,0x44,0x24,0x20,0xfe,0xff,0xff,0xff,0x48,0x89,0x5c,0x24,0x50,0x48,0x89,0x6c,0x24}},{0x673180,{0x48,0x89,0x54,0x24,0x10,0x53,0x48,0x83,0xec,0x30,0x48,0xc7,0x44,0x24,0x28,0xfe,0xff,0xff,0xff,0x48,0x8b,0xda,0xc7,0x44}},{0x246480,{0x48,0x8b,0xc4,0x55,0x41,0x54,0x41,0x55,0x41,0x56,0x41,0x57,0x48,0x8d,0x68,0xa9,0x48,0x81,0xec,0xb0,0x00,0x00,0x00,0x48}},{0x683780,{0x48,0x83,0xec,0x38,0x48,0xc7,0x44,0x24,0x20,0xfe,0xff,0xff,0xff,0x8b,0x01,0x85,0xc0,0x74,0x53,0x48,0x8d,0x4c,0x24,0x40}},{0x6733d0,{0x48,0x8b,0xc4,0x48,0x89,0x50,0x10,0x55,0x56,0x57,0x41,0x56,0x41,0x57,0x48,0x83,0xec,0x50,0x48,0xc7,0x40,0xb0,0xfe,0xff}},{0x672ee0,{0x48,0x89,0x54,0x24,0x10,0x53,0x48,0x83,0xec,0x30,0x48,0xc7,0x44,0x24,0x28,0xfe,0xff,0xff,0xff,0x48,0x8b,0xda,0xc7,0x44}},{0x6732d0,{0x48,0x8b,0xc4,0x48,0x89,0x50,0x10,0x55,0x56,0x57,0x41,0x56,0x41,0x57,0x48,0x83,0xec,0x50,0x48,0xc7,0x40,0xb0,0xfe,0xff}},{0xd500f0,{0x81,0xfa,0xc2,0x00,0x00,0x00,0x7d,0x24,0x48,0x63,0xd2,0x48,0x8d,0x04,0xd2,0x44,0x3b,0x84,0xc1,0x80,0x00,0x00,0x00,0x73}}};
static ParamFn originalSpellInit;
/* Validate against the LIVE parameter table before constructing equipment.
   Repository order: weapon=0, protector=1, accessory=2, goods=3.
   Confirm the parameter type string and sorted native index layout before use.
   Exact equipment row IDs only (including native affinity rows); no speculative
   reinforcement suffixes, category flags or custom weapon instance IDs. */
static const char* const inventoryTypeNames[]={"Goods","Weapon","Armor","Talisman"};
static int equipment_table_contains(U64 data,U32 type,U32 id){
 if(type<INV_WEAPON||type>INV_TALISMAN||!data)return 0;
 U8 hdr[64];U32 extent=0,n=0;
 if(!safe_read(data,hdr,64)||hdr[0x2d]!=0x85||hdr[0x2e]!=7)return 0;
 U32 size=read32(hdr);U64 typeOff=read64(hdr+16);
 const char* const names[]={"EQUIP_PARAM_WEAPON_ST","EQUIP_PARAM_PROTECTOR_ST","EQUIP_PARAM_ACCESSORY_ST"};
 const char* expected=names[type-1];U32 len=0;while(expected[len])len++;len++;
 char actual[32];if(size<64||size>0x4000000u||typeOff<64||typeOff>size||len>sizeof(actual)||!safe_read(data+typeOff,actual,len)||!same(actual,expected,len))return 0;
 if(!safe_read(data-16,&extent,4)||!safe_read(data-12,&n,4)||extent<64||extent>0x4000000u||n==0||n>65535)return 0;
 U16 rowCount;cp(&rowCount,hdr+10,2);if(n!=rowCount||extent<size)return 0;
 U64 index=data+((extent+15u)&~15u);U32 lo=0,hi=n;
 while(lo<hi){U32 mid=lo+(hi-lo)/2,pair[2];if(!safe_read(index+8ULL*mid,pair,8))return 0;if(pair[0]==id)return pair[1]<n;if(pair[0]<id)lo=mid+1;else hi=mid;}
 return 0;
}
static int equipment_exists(U32 type,U32 id){
 if(type<INV_WEAPON||type>INV_TALISMAN)return 0;
 U64 repo=0,table=0,storage=0,data=0;
 if(!safe_read((U64)base+0x3d88f78,&repo,8)||!repo)return 0;
 table=((U64(*)(U64,U32,U32))(base+0xd500f0))(repo,type-1,0);
 if(!table||!safe_read(table+0x80,&storage,8)||!storage||!safe_read(storage+0x80,&data,8)||!data)return 0;
 return equipment_table_contains(data,type,id);
}
static void note_injection(U32 cls,U32 id,U32 qty,U32 result,U32 code,U32 type){
 U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j>=CAP)return;
 Event*e=&events[j];e->id=36;e->caller=type;e->rcx=cls;e->rdx=id;e->r8=qty;e->r9=result;e->filter_result=code;e->tid=GetCurrentThreadId();__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);
}
static U64 inject_before_spells(U64 a,U64 b,U64 c,U64 d){
 U64 caller=(U64)__builtin_return_address(0),rva=caller-(U64)base;
 U32 err=GetLastError();U8 cls=255;U64 row=0,mgr=0,player=0,itemMgr=0;
 if(rva==0x258e53&&injectionHelpersReady&&enablePersistent&&configValid&&enableStats&&
    __atomic_load_n(&commitThread,__ATOMIC_ACQUIRE)==GetCurrentThreadId()&&b&&b==sessionPlayer&&
    safe_read((U64)base+0x3d64fb8,&mgr,8)&&mgr==a&&safe_read(mgr+8,&player,8)&&player==b&&
    safe_read(b+0xbf,&cls,1)&&cls<MAX_ORIGINS&&persistentValid[cls]&&
    safe_read(c+8,&row,8)&&row==(U64)resolved_origin_row(cls)&&
    safe_read((U64)base+0x3d70920,&itemMgr,8)&&itemMgr&&
    !__atomic_exchange_n(&injectionAttempted,1,__ATOMIC_ACQ_REL)){
  U32 slot=slotById[cls];
  if(slot<visibleCount&&validStats[slot]&&inventoryValid[slot]){
   for(U32 i=0;i<5;i++){
    U32 id=inventoryIds[slot][i],qty=inventoryQty[slot][i],type=inventoryType[slot][i];if(!qty||id==0xffffffffu)continue;
    U32 ctor=0;
    if(type==INV_GOODS){
     struct {U32 id,pad;U64 ptr;} h={0xffffffffu,0,0};
     ((void(*)(void*,U32))(base+0xd3cca0))(&h,id);
     if(!h.ptr||h.id!=id){note_injection(cls,id,qty,0xffffffffu,1,type);continue;}
     ctor=0x673180;
    }else{
     if(!equipment_exists(type,id)){note_injection(cls,id,qty,0xffffffffu,1,type);continue;}
     ctor=type==INV_WEAPON?0x6733d0:type==INV_ARMOR?0x672ee0:0x6732d0;
    }
    __declspec(align(16)) U8 item[32]={0};
    ((void(*)(U64,void*,U32))(base+ctor))(itemMgr,item,id);
    if(!read32(item)){note_injection(cls,id,qty,0xffffffffu,5,type);continue;}
    int ret=((int(*)(U64,void*,U32,U32,U32))(base+0x246480))(b+0x2b0,item,qty,(U32)d&255u,0);
    ((void(*)(void*))(base+0x683780))(item);
    note_injection(cls,id,qty,(U32)ret,ret<0?2:0,type);
   }
  }else note_injection(cls,0,0,0xffffffffu,3,0);
 }
 SetLastError(err);return originalSpellInit(a,b,c,d);
}
static ParamFn originalCommit;
static void note_commit(U64 caller,U32 stage){U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j>=CAP)return;Event*e=&events[j];e->id=32;e->caller=caller;e->tid=GetCurrentThreadId();e->rcx=sessionPlayer;e->rdx=stage;__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);}
static U64 final_commit(U64 a,U64 b,U64 c,U64 d){
 U64 caller=(U64)__builtin_return_address(0);U32 tid=GetCurrentThreadId();U32 err=GetLastError();
 int eligible=caller-(U64)base==0x9aa8ae&&__atomic_load_n(&newGameThread,__ATOMIC_ACQUIRE)==tid&&__atomic_load_n(&textActive,__ATOMIC_ACQUIRE)==tid;
 U64 manager=0,player=0; U8 cls=255;
 int matched=eligible&&enableCommit&&sessionPlayer&&safe_read((U64)base+0x3d64fb8,&manager,8)&&manager&&safe_read(manager+8,&player,8)&&player==sessionPlayer&&safe_read(player+0xbf,&cls,1)&&cls<MAX_ORIGINS;
 if(eligible){note_commit(caller,matched?1:3);if(matched){__atomic_store_n(&injectionAttempted,0,__ATOMIC_RELEASE);__atomic_store_n(&commitThread,tid,__ATOMIC_RELEASE);}}
 SetLastError(err);U64 ret=originalCommit(a,b,c,d);err=GetLastError();
 if(matched&&configValid&&enableStats){
  U32 si=slotById[cls];if(si<visibleCount&&inventoryValid[si]&&!injectionAttempted){for(U32 k=0;k<5;k++)if(inventoryQty[si][k]){note_injection(cls,0,0,0xffffffffu,4,0);break;}}
  U8 actualClass=255;U64 actualPlayer=0;
  if(safe_read(manager+8,&actualPlayer,8)&&actualPlayer==player&&safe_read(player+0xbf,&actualClass,1)){
   U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j<CAP){Event*e=&events[j];e->id=32;e->rdx=5;e->r8=actualClass;e->r9=cls;e->tid=tid;e->caller=caller;__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);}}
  U32 slot=0;while(slot<visibleCount&&configuredIds[slot]!=cls)slot++;
  if(slot<visibleCount&&validStats[slot]&&(masks[slot][RUNES_FIELD/64]&(1ULL<<(RUNES_FIELD%64)))){
   U64 current=0;U32 actual=0;
   if(safe_read(manager+8,&current,8)&&current==player&&safe_read(player+0x6c,&actual,4)){
    U32 j=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(j<CAP){Event*e=&events[j];e->id=32;e->caller=caller;e->tid=tid;e->rcx=player;e->rdx=4;e->r8=actual;e->r9=(U32)values[slot][RUNES_FIELD];__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);}
   }
  }
 }
 if(eligible){__atomic_store_n(&commitThread,0,__ATOMIC_RELEASE);note_commit(caller,2);__atomic_store_n(&newGameThread,0,__ATOMIC_RELEASE);__atomic_store_n(&creationThread,0,__ATOMIC_RELEASE);__atomic_store_n(&textActive,0,__ATOMIC_RELEASE);sessionPlayer=0;}
 SetLastError(err);return ret;
}

/* The class-base-specific virtual update is a tail jump into the native
   update method. Preserve its ABI and let the original update complete first.
   One auto-confirm per New Game, no timer or controller state writes. */
static int safe_read(U64 a,void*out,U64 n){U64 got=0;return a>=0x10000ULL && a<0x00007fffffffffffULL && ReadProcessMemory((HANDLE)(I64)-1,(void*)a,out,n,&got) && got==n;}
static void note_auto(U64 menu,U32 index,U32 row,U32 reason){
 __atomic_fetch_add(&site_counts[30],1,__ATOMIC_RELAXED);
 U32 i=__atomic_fetch_add(&count,1,__ATOMIC_RELAXED);if(i>=CAP)return;
 Event*e=&events[i];e->id=30;e->rcx=menu;e->rdx=row;e->r8=index;e->r9=reason;e->tid=GetCurrentThreadId();__atomic_store_n(&e->ready,1,__ATOMIC_RELEASE);
}
/* Native display-clip boolean setter, independently used by game UI Text clips.
   The captured constructor argument contains the native value at +8.
   Verify the live value and display chain before calling. Never retain a raw game
   object across New Game sessions; never modify the separate Type A/B dialog. */
static int root_visibility(int show){
 U64 v=0,data=0,display=0,vt=0,method=0,props=0,afterProps=0;U32 kind=0;U8 before=0,after=0;
 if(!rootValue||!safe_read(rootValue,&v,8)||v!=(U64)(base+0x2a99bc8)||!safe_read(rootValue+0x20,&kind,4)||(kind&0x8f)!=0x0a||!safe_read(rootValue+0x28,&data,8)||data!=rootData)return 0;
 if(!safe_read(data+0x88,&display,8)||!display||!safe_read(display,&vt,8)||vt<(U64)(base+0x29b4000)||vt>=(U64)(base+0x3b18000)||!safe_read(vt+0x290,&method,8)||method<(U64)(base+0x1000)||method>=(U64)(base+0x29a8000)||!safe_read(display+0xe0,&props,8)||!props||!safe_read(props+0x15a,&before,1))return 0;
 if(((before&4)!=0)==(show!=0))return 2;
 ((void(*)(void*,U8))(base+0xd870b0))((void*)rootValue,(U8)(show!=0));
 if(!safe_read(display+0xe0,&afterProps,8)||!afterProps||!safe_read(afterProps+0x15a,&after,1)||(((after&4)!=0)!=(show!=0)))return 0;
 return 1;
}
static void restore_visual(U64 m){
 if(visualHidden){int result=root_visibility(1);note_auto(m,0,2000,result?7:8);visualHidden=0;}
}
static void base_tick(void* obj,float dt,void* ctx){
 ((void(*)(void*,float,void*))(base+0x78f4f0))(obj,dt,ctx);
 if(!enableSkip||!configValid||!__atomic_load_n(&autoReady,__ATOMIC_ACQUIRE)||__atomic_load_n(&textActive,__ATOMIC_ACQUIRE))return;
 U32 err=GetLastError(); U64 m=(U64)obj,vt=0,vec[3],entry[2],nativeVec[2]; U32 idx=0xffffffffu, state=0xffffffffu,row=0; U32 rowData[3];float limit=0,elapsed=0;
 if(__atomic_load_n(&creationThread,__ATOMIC_ACQUIRE)!=GetCurrentThreadId()||m!=__atomic_load_n(&currentBaseMenu,__ATOMIC_ACQUIRE))goto done;
 if(!safe_read(m,&vt,8)||vt!=(U64)(base+0x2ae5868))goto done;
 if(__atomic_load_n(&autoAttempted,__ATOMIC_ACQUIRE)){
   if(visualHidden&&!handoffSeen&&GetTickCount64()-hiddenSince>2000)restore_visual(m);
   goto done;
 }
 if(!__atomic_exchange_n(&autoObserved,1,__ATOMIC_ACQ_REL))note_auto(m,0,0,3);
 if(visualHidden&&!handoffSeen&&GetTickCount64()-hiddenSince>2000)restore_visual(m);
 if(!safe_read(m+0x1e8,&state,4)||state>1)goto fallback;
 if(!safe_read(m+0x1278,&limit,4)||!safe_read(m+0x2300,&elapsed,4)||!(limit>=0.0f&&limit<=60.0f&&elapsed>=0.0f))goto fallback;
 if(!safe_read(m+0xb0c,&idx,4)||idx!=0)goto fallback;
 if(!safe_read(m+0x1290,nativeVec,16)||nativeVec[1]<=nativeVec[0]||nativeVec[1]-nativeVec[0]<0x210)goto fallback;
 if(!safe_read(m+0x2560,vec,24)||vec[1]<=vec[0]||vec[1]-vec[0]<16||vec[2]<vec[1]||!safe_read(vec[0],entry,16))goto fallback;
 row=(U32)entry[0];
 if(row!=2000||!safe_read(entry[1],rowData,12)||rowData[0]!=1||rowData[1]!=3100||rowData[2]!=3000){__atomic_store_n(&autoAttempted,1,__ATOMIC_RELEASE);note_auto(m,idx,row,2);goto fallback;}
 /* Hide once, before the native confirmation timer expires when possible.
    Bound the hidden waiting period; keep manual fallback for long waits. */
 if(enableHide&&!visualAttempted&&limit<=1.0f){visualAttempted=1;int result=root_visibility(0);if(result==1){visualHidden=1;hiddenSince=GetTickCount64();}note_auto(m,idx,row,result==1?4:result==2?6:5);}
 if(elapsed<limit)goto done;
 __atomic_store_n(&autoAttempted,1,__ATOMIC_RELEASE);note_auto(m,idx,row,1);SetLastError(err);
 ((void(*)(void*))(base+0x78f360))(obj);return;
 fallback: restore_visual(m);
 done: SetLastError(err);
}
#include "direct.inc"
static int fits(I64 d){return d>=-2147483648LL&&d<=2147483647LL;}
static U8* near_page(void){U64 b=(U64)base;U64 start=(b+0x5dfd600+0xffff)&~0xffffULL;for(U64 step=0;step<0x40000000;step+=0x10000){U8*p=VirtualAlloc((void*)(start+step),12288,0x3000,4);if(p){if(fits((I64)p-(I64)base-0x8a5f75)&&fits((I64)p-(I64)base-0x7d5aa5))return p;VirtualFree(p,0,0x8000);}}return 0;}
static int install(U8* page){U32 old;for(U32 i=0;i<N_SITES;i++){if(!active_site(i))continue;Site*s=&sites[i];U8*dst=page+i*256;if(i==30){const U8 jmp[]={0xff,0x25,0,0,0,0};U64 fn=(U64)&base_tick;cp(dst,jmp,6);cp(dst+6,&fn,8);continue;}if(i==0||i==10||i==11||i==32||i==33||i==34||i==35||i==36||(i>=13&&i<=16)){const U8 jmp[]={0xff,0x25,0,0,0,0};U64 fn=i==36?(U64)&inject_before_spells:i==35?(U64)&origin_gate:i==10?(U64)&origin_list:i==34?(U64)&audit_baseline:i==33?(U64)&category_name:i==32?(U64)&final_commit:i==0?(U64)&direct_base:i==11?(U64)&text_hook:i==13?(U64)&chara_direct:i==14?(U64)&chara_id:i==15?(U64)&chara_index:(U64)&name_lookup;cp(dst,jmp,6);cp(dst+6,&fn,8);U8*t=dst+128;cp(t,s->expected,s->len);cp(t+s->len,jmp,6);U64 next=(U64)(base+s->rva+s->len);cp(t+s->len+6,&next,8);if(i==36)originalSpellInit=(ParamFn)t;else if(i==35)originalGate=(ParamFn)t;else if(i==10)originalList=(ParamFn)t;else if(i==34)originalBaseline=(ParamFn)t;else if(i==33)originalNameCategory=(const WCHAR*(*)(void*,U32))t;else if(i==32)originalCommit=(ParamFn)t;else if(i==0)originalBase=(ParamFn)t;else if(i==11)originalText=(const WCHAR*(*)(void*,U32))t;else if(i==16)originalNameLookup=(const WCHAR*(*)(void*,U32))t;else originalParam[i-13]=(ParamFn)t;continue;}cp(dst,stubTemplate,sizeof(stubTemplate));U64 fn=(U64)&capture;cp(dst+STUB_ID_OFFSET,&i,4);cp(dst+STUB_FN_OFFSET,&fn,8);U32 n=sizeof(stubTemplate);cp(dst+n,s->expected,s->len);n+=s->len;const U8 jmp[]={0xff,0x25,0,0,0,0};cp(dst+n,jmp,6);n+=6;U64 next=(U64)(base+s->rva+s->len);cp(dst+n,&next,8);}
 if(!VirtualProtect(page,12288,0x20,&old)){msg("ERROR: cannot make probe stubs executable");return 0;}FlushInstructionCache(GetCurrentProcess(),page,12288);
 int installed=0;for(U32 i=0;i<N_SITES;i++){if(!active_site(i))continue;Site*s=&sites[i];U8*p=base+s->rva;U8*dst=page+i*256;I64 d=(I64)dst-(I64)(p+5);if(!fits(d)||!same(p,s->expected,24)){str("SKIP changed/unreachable site ");str(s->name);emit();continue;}
 if(!VirtualProtect(p,8,0x40,&old)){str("SKIP VirtualProtect ");str(s->name);emit();continue;}
 U8 patch[8];cp(patch,s->expected,8);patch[0]=0xe9;U32 rel=(U32)d;cp(patch+1,&rel,4);U64 expected=read64(s->expected), desired=read64(patch);int ok=__atomic_compare_exchange_n((U64*)p,&expected,desired,0,__ATOMIC_SEQ_CST,__ATOMIC_SEQ_CST);FlushInstructionCache(GetCurrentProcess(),p,8);U32 temp;BOOL restore=VirtualProtect(p,8,old,&temp);
 str(ok?"HOOK ":"SKIP atomic compare failed ");str(s->name);field(" rva=",s->rva);field(" stub=",(U64)dst);if(!restore)str(" WARNING protection restore failed");emit();if(ok)installed++;}
 return installed;}
static void dump(U32 i,Event*e){if(e->id==36){str("INVENTORY ");str(e->filter_result==0?"native add returned success":e->filter_result==1?"skipped invalid or unavailable item ID":e->filter_result==2?"native add failed":e->filter_result==3?"invalid plan":e->filter_result==5?"constructor returned empty handle":"commit hook not reached; grant skipped");str(" class=");dec(e->rcx);str(" type=");str(e->caller<4?inventoryTypeNames[e->caller]:"Unknown");str(" id=");dec(e->rdx);str(" quantity=");dec(e->r8);field(" native_result=",e->r9);emit();return;}if(e->id==34){
 str("BASELINE ");str(e->r9?"MATCH":"MISMATCH");str(" class=");dec(e->rdx);str(" slot=");dec(e->r8);field(" caller_rva=",e->caller-(U64)base);emit();
 const char* names[10]={"Level","VIG","END","MND","STR","DEX","ExtraCB","INT","FAI","ARC"};
 for(U32 k=0;k<2;k++){str(k?"  EXPECTED":"  ACTUAL");for(U32 q=0;q<10;q++){str(" ");str(names[q]);str("=");dec(read32(e->sn[k].bytes+q*4));}emit();}return;
 }if(e->id==33){str("NATIVE NAME replacement id=");dec(e->rdx);str(" slot=");dec(e->r8);str(e->r9==2?" scope=outside_creation":" scope=creation");field(" caller_rva=",e->caller-(U64)base);emit();return;}if(e->id==32){if(e->rdx==5){str("COMMIT class expected=");dec(e->r9);str(" actual=");dec(e->r8);emit();return;}if(e->rdx==4){str("COMMIT starting runes expected=");dec(e->r9);str(" actual=");dec(e->r8);emit();return;}str(e->rdx==1?"COMMIT native new-character initializer entered":e->rdx==2?"COMMIT initializer returned; New Game substitution closed":"COMMIT initializer entered; player validation failed or option disabled");field(" player=",e->rcx);emit();return;}if(e->id==30){str(e->r9==10?"DIRECT precondition failed; original class task retained":e->r9==11?"DIRECT constructing native body-type, character-init and editor tasks":e->r9==12?"DIRECT sequence constructed; class task omitted; editor task appended":e->r9==1?"AUTO default confirmation requested":e->r9==3?"AUTO native update reached; waiting for readiness":e->r9==4?"VISUAL base movie flag cleared":e->r9==5?"VISUAL hide skipped: native root validation or setter failed":e->r9==6?"VISUAL base movie flag already clear":e->r9==7?"VISUAL base movie restored for manual fallback":e->r9==8?"VISUAL restore failed; restart with HidePrerenderedBaseMenu=0":"AUTO skipped: base row mismatch; manual menu retained");field(" menu=",e->rcx);str(" index=");dec(e->r8);str(" row=");dec(e->rdx);emit();return;}if(e->id==11||e->id==16){str(e->id==16?"NAME replacement id=":"TEXT replacement id=");dec(e->rdx);if(e->id==16){str(" slot=");dec(e->r8);if(e->caller>=(U64)base&&e->caller<(U64)base+0x5dfd600)field(" caller_rva=",e->caller-(U64)base);str(" original=");}else str(e->r8==1?" name original=":" description original=");for(U32 k=0;k+1<e->sn[0].len;k+=2){U16 ch=(U16)e->sn[0].bytes[k]|((U16)e->sn[0].bytes[k+1]<<8);if(!ch)break; if(ch=='\n'||ch=='\r')str(" ");else if(ch>=32&&ch<127){line[lp++]=(char)ch;}else str("?");}emit();return;}str("EVENT ");dec(i+1);str(" observed_ms=");dec(GetTickCount64()-started);str(" ");str(e->id<N_SITES?sites[e->id].name:"unknown");field(" tid=",e->tid);if(e->caller>=(U64)base&&e->caller<(U64)base+0x5dfd600)field(" caller_rva=",e->caller-(U64)base);else field(" caller_va=",e->caller);field(" rcx=",e->rcx);field(" rdx=",e->rdx);if(e->id==5||e->id==7||e->id==8||e->id==9||e->id==10||e->id>=13){str(" edx=");dec((U32)e->rdx);str(" r8d=");dec((U32)e->r8);}field(" r8=",e->r8);field(" r9=",e->r9);field(" rsp=",e->rsp);emit();if(e->filter_result>=10){str(e->filter_result==17?"  PERSISTENT origin row supplied slot=":e->filter_result==15?"  KEEPSAKE override applied slot=":e->filter_result==16?"  COMMIT override applied slot=":e->filter_result==11?"  PREVIEW override applied slot=":e->filter_result==12?"  PREVIEW skipped: invalid configuration or level/stat sum slot=":e->filter_result==13?"  PREVIEW skipped: native row layout or source mismatch slot=":"  PREVIEW write failed slot=");dec(e->r8);if(e->filter_result==17){str(e->r9?" scope=outside_new_game":" scope=new_game");str(e->rsp?" source=live_regulation":" source=legacy_or_synthetic");}emit();}else if(e->filter_result){str(e->filter_result==1?"  ARRAY applied: Origin 100200 count 12 -> ":e->filter_result==2?"  ARRAY skipped: source validation mismatch; native list unchanged; configured=":"  ARRAY write failed; configured=");dec(visibleCount);emit();}for(U32 j=0;j<3;j++){Snapshot*t=&e->sn[j];if(!t->addr)continue;str("  SNAP ");dec(j);field(" addr=",t->addr);str(" bytes=");dec(t->len);str(" data=");for(U32 k=0;k<t->len;k++){if(k&&!(k%8))str(" ");U8 v=t->bytes[k];line[lp++]="0123456789ABCDEF"[v>>4];line[lp++]="0123456789ABCDEF"[v&15];}emit();}}
/* Startup-only roster parsing. Reject partial numeric strings and overflow. */
static int roster_number(const WCHAR*b,U32 n,U32 max,U32*out){
 if(!n||n>=16)return 0;U32 v=0;
 for(U32 i=0;i<n;i++){if(b[i]<'0'||b[i]>'9')return 0;U32 d=b[i]-'0';if(v>max/10u||(v==max/10u&&d>max%10u))return 0;v=v*10u+d;}
 *out=v;return 1;
}
static U32 read_roster_number(const WCHAR*sec,const WCHAR*key,U32 max){WCHAR b[16];U32 n=GetPrivateProfileStringW(sec,key,L"",b,16,path),v=0;return n<15&&roster_number(b,n,max,&v)?v:0xffffffffu;}
/* Derive the roster from contiguous Slot00..Slot31. Missing or malformed entries after a gap are rejected. */
static U32 detect_roster_count(void){
 U32 count=0,gap=0,used=0;
 for(U32 i=0;i<MAX_ORIGINS;i++){
  WCHAR key[8]=L"Slot00",b[16];key[4]='0'+i/10;key[5]='0'+i%10;
  U32 n=GetPrivateProfileStringW(L"Origins",key,L"!",b,16,path),id=0;
  if(n==1&&b[0]=='!'){gap=1;continue;}
  if(gap||n>=15||!roster_number(b,n,MAX_ORIGINS-1,&id)||(used&(1u<<id)))return 0;
  used|=1u<<id;count++;
 }
 return count;
}
static int read_origin_text(const WCHAR*sec,const WCHAR*key,WCHAR*out,U32 cap){WCHAR b[257];if(cap>256)return 0;U32 n=GetPrivateProfileStringW(sec,key,L"",b,cap+1,path);if(!n||n>=cap)return 0;cp(out,b,(n+1)*sizeof(WCHAR));return 1;}
static U32 worker(void*arg){(void)arg;openlog();if(logh==INVALID)return 0;started=GetTickCount64();msg("CustomOriginsProbe 0.34-test | Phase 11I performance | private modded sessions");
 U32 pn=GetModuleFileNameW(self,path,1024); if(pn&&pn<1000){while(pn&&path[pn-1]!='\\'&&path[pn-1]!='/')pn--;const WCHAR ini[]=L"CustomOriginsProbe.ini";cp(path+pn,ini,sizeof(ini));forceSeamlessCompatibility=GetPrivateProfileIntW(L"General",L"SeamlessCompatibility",0,path)==1;visibleCount=detect_roster_count();enablePersistent=1;enableRebirthAudit=verboseDiagnostics;enableCommit=1;enableSkip=0;enableDirect=0;enableHide=0;
 if(visibleCount>0 && visibleCount<=MAX_ORIGINS){configValid=1;U32 used=0; for(U32 i=0;i<visibleCount;i++){WCHAR key[8]=L"Slot00";key[4]='0'+i/10;key[5]='0'+i%10; U32 id=read_roster_number(L"Origins",key,MAX_ORIGINS-1); configuredIds[i]=id; if(id>=MAX_ORIGINS || (used&(1u<<id))){str("CONFIG invalid or duplicate class ID at slot=");dec(i);emit();configValid=0;break;} used|=1u<<id; U32 j=0;while(j<12 && expectedValues[j]!=id)j++; customRows[i].classId=id;customRows[i].textId=j<12?297130+j:SYNTH_TEXT+id;customRows[i].reserved=0;}} enableText=1; if(configValid && enableText){for(U32 i=0;i<visibleCount;i++){WCHAR section[9]=L"Origin00";section[6]='0'+i/10;section[7]='0'+i%10;if(!read_origin_text(section,L"Name",customNames[i],64)||!read_origin_text(section,L"Description",customDescriptions[i],256)){str("CONFIG missing or oversized name/description at slot=");dec(i);emit();configValid=0;break;}}} }
 str("CONFIG VerboseDiagnostics=");dec(verboseDiagnostics);emit();str("CONFIG EnableRebirthAudit=");dec(enableRebirthAudit);emit();str("CONFIG EnableKeepsakeAndCommit=");dec(enableCommit);emit();str("CONFIG DirectBodyTypeMenu=");dec(enableDirect);emit();str("CONFIG SkipCharacterBaseMenu=");dec(enableSkip);emit();str("CONFIG HidePrerenderedBaseMenu=");dec(enableHide);emit();load_stats();for(U32 i=0;i<visibleCount&&i<MAX_ORIGINS;i++)if(validStats[i])prepare_inventory(i);prepare_persistent();if(configValid){if(!enablePersistent||!enableStats||!enableText||configuredIds[0]>=12)configValid=0;for(U32 i=0;i<visibleCount&&i<MAX_ORIGINS;i++)if(!validStats[i]||!persistentValid[configuredIds[i]]||!customNames[i][0]||!customDescriptions[i][0])configValid=0;}str("CONFIG EnablePersistentOrigins=");dec(enablePersistent);emit();str("CONFIG EnableCustomStats=");dec(enableStats);emit();for(U32 i=0;i<visibleCount&&i<MAX_ORIGINS;i++){str("CONFIG preview slot=");dec(i);str(" valid=");dec(validStats[i]);field(" mask=",masks[i][0]);field(" maskHigh=",masks[i][1]);emit();if(masks[i][RUNES_FIELD/64]&(1ULL<<(RUNES_FIELD%64))){str("CONFIG starting runes slot=");dec(i);str(" value=");dec((U32)values[i][RUNES_FIELD]);emit();}if(memoryPlan[i]||(masks[i][MEMORY_FIELD/64]&(1ULL<<(MEMORY_FIELD%64)))){str("CONFIG memory slots slot=");dec(i);str(" requested=");dec((U32)values[i][MEMORY_FIELD]);str(" plan=");dec(memoryPlan[i]);emit();}if(!inventoryValid[i]){str("CONFIG invalid inventory plan slot=");dec(i);emit();}else for(U32 k=0;k<5;k++)if(inventoryQty[i][k]){str("CONFIG inventory slot=");dec(i);str(" entry=");dec(k+1);str(" type=");str(inventoryType[i][k]<4?inventoryTypeNames[inventoryType[i][k]]:"Unknown");str(" id=");dec(inventoryIds[i][k]);str(" qty=");dec(inventoryQty[i][k]);emit();}}
 str("CONFIG EnableCustomText=");dec(enableText);emit();str("CONFIG VisibleOrigins=");dec(visibleCount);str(" valid=");dec(configValid);emit();if(configValid){for(U32 i=0;i<visibleCount;i++){str("CONFIG slot=");dec(i);str(" class=");dec(configuredIds[i]);str(" text=");dec(customRows[i].textId);emit();}}else msg("CONFIG disabled or invalid: native list retained. Do not load or save custom characters until configuration is corrected."); base=(U8*)GetModuleHandleW(0);field("image_base=",(U64)base);emit();if(!base||read32(base+0x3c)>0x1000){msg("ERROR invalid PE");flush();return 0;}U8*pe=base+read32(base+0x3c);if(read32(pe)!=0x4550||read32(pe+8)!=0x6aabf7e7||read32(pe+24+56)!=0x5dfd600){msg("ERROR executable build mismatch; no hooks applied");flush();return 0;}HMODULE seamless=GetModuleHandleW(L"ersc.dll");seamlessCompatibility=forceSeamlessCompatibility||seamless!=0;
 reserveLegacyMenuHooks=!enableSkip;
 if(reserveLegacyMenuHooks){enableHide=0;msg("COMPAT native class menu retained; legacy update and confirmation hooks reserved for gallery");}
 str("COMPAT Seamless module detected=");dec(seamless!=0);str(" forced=");dec(forceSeamlessCompatibility);str(" enabled=");dec(seamlessCompatibility);emit();
 if(seamlessCompatibility){enableHide=0;msg("COMPAT native confirmation and legacy automatic fallback left unhooked");if(!same(base+sites[31].rva,sites[31].expected,24))msg("COMPAT base_native_confirm differs from original; preserved without modification");}
 U32 conflicts=0;for(U32 i=0;i<N_SITES;i++){if(!active_site(i))continue;if(!same(base+sites[i].rva,sites[i].expected,24)){str("ERROR prologue mismatch: ");str(sites[i].name);field(" rva=",sites[i].rva);emit();conflicts++;}}if(conflicts){msg("No hooks applied.");flush();return 0;}const U8 check_78f4f0[]={0x48,0x89,0x5c,0x24,0x10,0x48,0x89,0x6c,0x24,0x18,0x48,0x89,0x74,0x24,0x20,0x57};if(active_site(30)&&!same(base+0x78f4f0,check_78f4f0,sizeof(check_78f4f0))){msg("ERROR native helper signature mismatch");flush();return 0;}const U8 check_73b120[]={0x8b,0x81,0xd4,0x00,0x00,0x00,0xc3,0x48,0x8d,0x64,0x24,0x08,0xff,0x64,0x24,0xf8};if(!same(base+0x73b120,check_73b120,sizeof(check_73b120))){msg("ERROR native helper signature mismatch");flush();return 0;}const U8 check_d870b0[]={ 0x40,0x57,0x48,0x83,0xec,0x20,0x8b,0x41,0x20,0x0f,0xb6,0xfa,0x25,0x8f,0x00,0x00,0x00,0x3c,0x0a,0x75,0x5f,0x48,0x89,0x5c };if(enableHide&&!same(base+0xd870b0,check_d870b0,sizeof(check_d870b0))){msg("WARNING native clip helper mismatch; visual suppression disabled");enableHide=0;}injectionHelpersReady=1;for(U32 i=0;i<sizeof(injectionChecks)/sizeof(injectionChecks[0]);i++)if(!same(base+injectionChecks[i].rva,injectionChecks[i].bytes,24))injectionHelpersReady=0;if(!injectionHelpersReady)msg("WARNING inventory helper mismatch; grants disabled");directVerified=1;for(U32 i=0;i<sizeof(directChecks)/sizeof(directChecks[0]);i++)if(!same(base+directChecks[i].rva,directChecks[i].bytes,24)){directVerified=0;field("WARNING direct native helper mismatch rva=",directChecks[i].rva);emit();} if(!directVerified)msg("WARNING direct native helper mismatch; original class task retained");HMODULE pin=0;if(!GetModuleHandleExW(5,(const WCHAR*)self,&pin)){msg("ERROR could not pin DLL; no hooks applied");flush();return 0;}U8* page=near_page();if(!page){msg("ERROR cannot allocate nearby executable stubs; no hooks applied");flush();return 0;}U32 expectedHooks=active_count();int n=install(page);if(n!=expectedHooks)configValid=0;__atomic_store_n(&autoReady,n==expectedHooks,__ATOMIC_RELEASE);str("READY hooks=");dec(n);str("/");dec(expectedHooks);str("; start capture now");emit();flush();if(!n)return 0;
 U32 cursor=0,marker=0;int was=0,full=0;for(;;){int wrote=0;while(cursor<CAP&&__atomic_load_n(&events[cursor].ready,__ATOMIC_ACQUIRE)){dump(cursor,&events[cursor]);cursor++;wrote=1;}int down=verboseDiagnostics&&(GetAsyncKeyState(0x77)&0x8000)!=0;if(down&&!was){str("MARK ");dec(++marker);str(" observed_ms=");dec(GetTickCount64()-started);str(" reserved_events=");dec(__atomic_load_n(&count,__ATOMIC_RELAXED));emit();for(U32 j=0;j<N_SITES;j++){str("  COUNT ");str(sites[j].name);str("=");dec(__atomic_load_n(&site_counts[j],__ATOMIC_RELAXED));emit();}wrote=1;}was=down;if(cursor==CAP&&!full){msg("CAP reached; no further events stored. Restart to collect again.");full=1;wrote=1;}if(wrote)flush();Sleep(verboseDiagnostics?50:(wrote?250:1000));} }
BOOL DllMain(HMODULE h,U32 reason,void*reserved){(void)reserved;if(reason==1){self=h;DisableThreadLibraryCalls(h);HANDLE t=CreateThread(0,0,worker,0,0,0);if(t)CloseHandle(t);}return 1;}
