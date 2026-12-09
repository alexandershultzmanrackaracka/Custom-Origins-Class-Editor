package main

import (
	"bytes"
	"crypto/aes"
	"crypto/rand"
	"crypto/rsa"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makePacked(path string, data []byte) ([]byte, []byte) {
	// One bucket, one ER file record, AES key and one encrypted range. 64-bit BDT offset.
	padded := (len(data) + 15) &^ 15
	bdt := make([]byte, 32+padded)
	copy(bdt[32:], data)
	b := make([]byte, 112)
	copy(b, "BHD5")
	b[4] = 255
	le.PutUint32(b[8:], 1)
	le.PutUint32(b[12:], uint32(len(b)))
	le.PutUint32(b[16:], 1)
	le.PutUint32(b[20:], 28)
	le.PutUint32(b[28:], 1)
	le.PutUint32(b[32:], 36)
	le.PutUint64(b[36:], archiveHash(path))
	le.PutUint32(b[44:], uint32(padded))
	le.PutUint32(b[48:], uint32(len(data)))
	le.PutUint64(b[52:], 32)
	le.PutUint64(b[68:], 76)
	key := []byte("0123456789abcdef")
	copy(b[76:], key)
	le.PutUint32(b[92:], 1)
	le.PutUint64(b[96:], 0)
	le.PutUint64(b[104:], uint64(padded))
	c, _ := aes.NewCipher(key)
	for i := 32; i < len(bdt); i += 16 {
		c.Encrypt(bdt[i:i+16], bdt[i:i+16])
	}
	return b, bdt
}
func TestArchiveKeys(t *testing.T) {
	for _, s := range archiveOrder {
		k, e := parseArchiveKey(archiveKeys[s])
		if e != nil {
			t.Fatal(s, e)
		}
		t.Log(s, k.N.BitLen(), k.E)
	}
}
func TestArchiveHash(t *testing.T) {
	if archiveHash(`MSG\ENGUS\ITEM.MSGBND.DCX`) != archiveHash("/msg/engus/item.msgbnd.dcx") {
		t.Fatal("path normalization")
	}
	if archiveHash("/a") != 0x18cc {
		t.Fatal("hash algorithm", archiveHash("/a"))
	}
}
func TestArchiveRSA(t *testing.T) {
	k, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	b := make([]byte, 510)
	copy(b, "BHD5")
	copy(b[250:], "across block boundary")
	enc := make([]byte, 512)
	for i := 0; i < 2; i++ {
		x := new(big.Int).SetBytes(b[i*255 : (i+1)*255])
		x.Exp(x, k.D, k.N).FillBytes(enc[i*256 : (i+1)*256])
	}
	got, e := decodeIndex(enc, archiveKey{k.N, big.NewInt(int64(k.E))})
	if e != nil || !bytes.Equal(b, got) {
		t.Fatal(e)
	}
}
func TestPackedRead(t *testing.T) {
	p := "/msg/engus/item.msgbnd"
	data := fakeBinder("WeaponName.fmg", fakeFMG())
	b, d := makePacked(p, data)
	a, e := parseIndex(b, map[uint64]bool{archiveHash(p): true})
	if e != nil {
		t.Fatal(e)
	}
	got, e := a.readEntry(bytes.NewReader(d), uint64(len(d)), a.entries[archiveHash(p)])
	if e != nil || !bytes.Equal(got, data) {
		t.Fatal(e)
	}
	m, e := loadNamesBytes(got, "Data0.bdt:"+p)
	if e != nil || m["Weapon"][100].Text != "Sword" {
		t.Fatal(m, e)
	}
	for i := 0; i < len(b); i++ {
		_, _ = parseIndex(b[:i], map[uint64]bool{archiveHash(p): true})
	}
	ent := a.entries[archiveHash(p)]
	ent.offset = 1 << 40
	if _, e = a.readEntry(bytes.NewReader(d), uint64(len(d)), ent); e == nil {
		t.Fatal("invalid offset accepted")
	}
	le.PutUint64(b[104:], 99999)
	if _, e = a.readEntry(bytes.NewReader(d), uint64(len(d)), a.entries[archiveHash(p)]); e == nil {
		t.Fatal("invalid AES range accepted")
	}
}
func TestPackedFolder(t *testing.T) {
	reg := os.Getenv("REG_TEST")
	if reg == "" {
		t.Skip("REG_TEST unset")
	}
	g := t.TempDir()
	r, e := os.ReadFile(reg)
	if e != nil {
		t.Fatal(e)
	}
	put(t, filepath.Join(g, "regulation.bin"), r)
	for i, stem := range []string{"item", "item_dlc01"} {
		b, d := makePacked("/msg/engus/"+stem+".msgbnd", fakeBinder("WeaponName.fmg", fakeFMG()))
		a := []string{"Data0", "DLC"}[i]
		put(t, filepath.Join(g, a+".bhd"), b)
		put(t, filepath.Join(g, a+".bdt"), d)
	}
	f, e := discoverGame(g)
	if e != nil {
		t.Fatal(e)
	}
	db, e := readGameFiles(f)
	if e != nil || len(db.Loaded) != 2 || len(db.Items) != 7277 || len(db.Failures) != 0 {
		t.Fatal(db.Loaded, db.Failures, e)
	}
	if !strings.HasPrefix(db.Names["Weapon"][100].Source, "DLC.bdt:") {
		t.Fatal(db.Names)
	}
	put(t, filepath.Join(g, "msg", "engus", "item_dlc01.msgbnd"), fakeBinder("WeaponName.fmg", fakeFMG()))
	f, e = discoverGame(g)
	if e != nil {
		t.Fatal(e)
	}
	db, e = readGameFiles(f)
	if e != nil || !strings.HasPrefix(db.Names["Weapon"][100].Source, "item_dlc01.msgbnd / ") {
		t.Fatal(db.Loaded, e)
	}
}
func TestActualCompressedBinders(t *testing.T) {
	for _, stem := range messageStems {
		p := os.Getenv("MSG_TEST_" + strings.ToUpper(stem))
		if p == "" {
			t.Skip("message paths unset")
		}
		data, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		path := "/msg/engus/" + stem + ".msgbnd.dcx"
		b, d := makePacked(path, data)
		a, e := parseIndex(b, map[uint64]bool{archiveHash(path): true})
		if e != nil {
			t.Fatal(e)
		}
		got, e := a.readEntry(bytes.NewReader(d), uint64(len(d)), a.entries[archiveHash(path)])
		if e != nil || !bytes.Equal(got, data) {
			t.Fatal(stem, e)
		}
		t.Log(stem, len(got), "bytes identical; Kraken not decoded")
	}
}

func TestLargeOffsetAndReadOnly(t *testing.T) {
	p := "/msg/engus/item.msgbnd"
	data := fakeBinder("WeaponName.fmg", fakeFMG())
	b, d := makePacked(p, data)
	// Sparse file: exercise the 64-bit seek path without allocating gigabytes.
	offset := int64(5) << 30
	le.PutUint64(b[52:], uint64(offset))
	f, e := os.CreateTemp(t.TempDir(), "data*.bdt")
	if e != nil {
		t.Fatal(e)
	}
	name := f.Name()
	if _, e = f.WriteAt(d[32:], offset); e != nil {
		f.Close()
		t.Fatal(e)
	}
	f.Close()
	a, e := parseIndex(b, map[uint64]bool{archiveHash(p): true})
	if e != nil {
		t.Fatal(e)
	}
	f, e = os.Open(name)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, _ := f.Stat()
	got, e := a.readEntry(f, uint64(st.Size()), a.entries[archiveHash(p)])
	if e != nil || !bytes.Equal(got, data) {
		t.Fatal(e)
	}
	unchanged := make([]byte, len(d)-32)
	if _, e = f.ReadAt(unchanged, offset); e != nil || !bytes.Equal(unchanged, d[32:]) {
		t.Fatal("archive changed", e)
	}
}
