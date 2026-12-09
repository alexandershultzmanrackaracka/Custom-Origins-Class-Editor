.intel_syntax noprefix
.text
.global probe_stub
probe_stub:
 pushfq
 push rax
 push rcx
 push rdx
 push r8
 push r9
 push r10
 push r11
 sub rsp, 0x88
 movdqu [rsp+0x20], xmm0
 movdqu [rsp+0x30], xmm1
 movdqu [rsp+0x40], xmm2
 movdqu [rsp+0x50], xmm3
 movdqu [rsp+0x60], xmm4
 movdqu [rsp+0x70], xmm5
 mov ecx, 0x12345678
 lea rdx, [rsp+0x88]
 movabs rax, 0x1122334455667788
 call rax
 movdqu xmm0, [rsp+0x20]
 movdqu xmm1, [rsp+0x30]
 movdqu xmm2, [rsp+0x40]
 movdqu xmm3, [rsp+0x50]
 movdqu xmm4, [rsp+0x60]
 movdqu xmm5, [rsp+0x70]
 add rsp, 0x88
 pop r11
 pop r10
 pop r9
 pop r8
 pop rdx
 pop rcx
 pop rax
 popfq
