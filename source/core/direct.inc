/* Direct replacement of the base-screen task with the game's body dialog and
   native character-init closure. No class screen is constructed in this path.
   The original caller's parent context is preserved, not a fabricated menu. */
static ParamFn originalBase;
static U32 enableDirect;
static U32 directVerified;
#include "direct_checks.h"
static void release_task(U64 *h){
 U64 p=*h; if(!p)return; *h=0;
 int n=((int(*)(U64))(base+0x1ebd760))(p+8);
 if(n==1){U64 v=read64((void*)p);((void(*)(U64))read64((void*)v))(p);}
}
static void release_string(U8 *s){
 if(read64(s+0x28)>=8){U64 a=read64(s+8),p=read64(s+0x10);if(a&&p){U64 v=read64((void*)a);((void(*)(U64,U64))read64((void*)(v+0x68)))(a,p);}}
}
static U64 direct_base(U64 a,U64 b,U64 c,U64 d){
 U64 caller=(U64)__builtin_return_address(0); Frame f={0};f.caller=caller;f.rcx=a;f.rdx=b;f.r8=c;f.r9=d;capture(0,&f);
 if(!enableDirect||!directVerified||!enableSkip||!configValid||!__atomic_load_n(&autoReady,__ATOMIC_ACQUIRE)||caller-(U64)base!=0x7e4098||(c&255)!=0x43)return originalBase(a,b,c,d);
 U32 cls=configuredIds[0],idx=0;while(idx<12&&expectedValues[idx]!=cls)idx++;if(idx>=12)return originalBase(a,b,c,d);U32 baseRow=2000+idx;
 U64 manager=0,repo=0,parent=0;U32 row[8]={0};U64 handle[2]={0};
 if(!safe_read((U64)base+0x3d72840,&manager,8)||!manager||!safe_read((U64)base+0x3d88f78,&repo,8)||!repo||!safe_read(b,&parent,8)||!parent){note_auto(b,idx,baseRow,10);return originalBase(a,b,c,d);}
 ((U64(*)(U64*,U32))(base+0xd26ca0))(handle,baseRow);
 if((U32)handle[0]!=baseRow||!safe_read(handle[1],row,32)||row[0]!=1||row[1]!=3100+2*cls||row[2]!=3000+cls||row[3]!=6+cls){note_auto(b,idx,baseRow,10);return originalBase(a,b,c,d);}
 U8 *builder=VirtualAlloc(0,0x2000,0x3000,4);if(!builder){note_auto(b,idx,baseRow,10);return originalBase(a,b,c,d);}
 U64 closure[8]={0}; closure[0]=(U64)base+0x2ae5bd0;closure[2]=baseRow;closure[3]=handle[1];closure[7]=(U64)closure;
 U64 init=0,dialog=0,combined=0,editor=0,complete=0;
 note_auto(b,idx,baseRow,11);
 ((U64(*)(U64*,U64*,U64))(base+0x745d60))(&init,closure,2);
 if(!init){VirtualFree(builder,0,0x8000);note_auto(b,idx,baseRow,10);return originalBase(a,b,c,d);}
 __declspec(align(16)) U8 title[56]={0},typeA[56]={0},typeB[56]={0};
 typedef U64 (*StrFn)(U8*,U32);StrFn text=(StrFn)(base+0x761c70);
 text(typeB,0x466f6);text(typeA,0x466f5);text(title,0x466f4);
 U32 kind=23;U64 cfg[3]={((U64)2<<32)|100,1,(U64)base+0x2a994a0};
 U64 obj=((U64(*)(U8*,U64,U8*,U32*,U32))(base+0x7b0a60))(builder,b,title,&kind,0);
 typedef U64(*OptFn)(U64,U8*,U64,U64*,U32);OptFn opt=(OptFn)(base+0x7b2bc0);
 obj=opt(obj,typeA,2,cfg,0);obj=((U64(*)(U64))(base+0x7b2e90))(obj);obj=opt(obj,typeB,2,cfg,0);
 ((U64(*)(U64,U64*,U32))(base+0x7b2420))(obj,&dialog,0);
 /* Native 8A50F0 builds the editor via 7E4430. Its argument is the
    parent context at menu+0x50; the body dialog uses the same context.
    Here b is the original New Game parent context, already validated. */
 ((U64(*)(U64*,U64))(base+0x7e4430))(&editor,b);
 if(dialog&&init&&editor){
   typedef U64(*JoinFn)(U64*,U64*,U64*);JoinFn join=(JoinFn)(base+0x7a8ee0);
   join(&dialog,&combined,&init);
   if(combined)join(&combined,&complete,&editor);
 }
 release_task(&editor);release_task(&combined);
 release_task(&dialog);release_task(&init);
 ((void(*)(U8*))(base+0x7b1470))(builder);
 release_string(title);release_string(typeA);release_string(typeB);VirtualFree(builder,0,0x8000);
 if(!complete){note_auto(b,idx,baseRow,10);return originalBase(a,b,c,d);}
 *(U64*)a=complete;note_auto(b,idx,baseRow,12);return a;
}
