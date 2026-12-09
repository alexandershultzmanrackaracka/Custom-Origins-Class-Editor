package main

import (
	"crypto/aes"
	"encoding/asn1"
	"encoding/base64"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// Read-only selective access to ER PC BHD5/BDT archives. No game files are written.
// Layout reference: https://github.com/JKAnderson/SoulsFormats/blob/master/SoulsFormats/Formats/BHD5.cs
var archiveOrder = []string{"Data0", "DLC", "Data1", "Data2", "Data3"}
var messageStems = []string{"item", "item_dlc01", "item_dlc02"}

type archiveKey struct{ N, E *big.Int }

func parseArchiveKey(s string) (archiveKey, error) {
	var k archiveKey
	b, e := base64.StdEncoding.DecodeString(s)
	if e != nil {
		return k, e
	}
	rest, e := asn1.Unmarshal(b, &k)
	if e != nil {
		return k, e
	}
	if len(rest) != 0 || k.N == nil || k.E == nil || k.N.BitLen() != 2048 || k.E.Sign() <= 0 || k.E.BitLen() > 32 {
		return k, fmt.Errorf("invalid archive public key")
	}
	return k, nil
}
func decodeIndex(b []byte, k archiveKey) ([]byte, error) {
	if len(b) >= 4 && string(b[:4]) == "BHD5" {
		return b, nil
	}
	if len(b) == 0 || len(b)%256 != 0 || len(b) > maxSize || k.N == nil || k.E == nil {
		return nil, fmt.Errorf("invalid RSA archive index length or key")
	}
	out := make([]byte, len(b)/256*255)
	var x big.Int
	for i, j := 0, 0; i < len(b); i, j = i+256, j+255 {
		x.SetBytes(b[i : i+256])
		if x.Cmp(k.N) >= 0 {
			return nil, fmt.Errorf("RSA block exceeds modulus")
		}
		x.Exp(&x, k.E, k.N)
		if x.BitLen() > 2040 {
			return nil, fmt.Errorf("invalid RSA decoded block at %d", i)
		}
		x.FillBytes(out[j : j+255])
	}
	if string(out[:4]) != "BHD5" {
		return nil, fmt.Errorf("archive key/header mismatch")
	}
	return out, nil
}
func archiveHash(p string) uint64 {
	p = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(p), "\\", "/"))
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	var h uint64
	for _, c := range utf16.Encode([]rune(p)) {
		h = h*0x85 + uint64(c)
	}
	return h
}

type packedEntry struct{ offset, padded, size, keyOffset uint64 }
type archiveIndex struct {
	data    []byte
	entries map[uint64]packedEntry
}

func parseIndex(b []byte, wanted map[uint64]bool) (archiveIndex, error) {
	a := archiveIndex{entries: map[uint64]packedEntry{}}
	if len(b) < 28 || string(b[:4]) != "BHD5" || b[4] != 0xff || le.Uint32(b[8:12]) != 1 {
		return a, fmt.Errorf("unsupported ER BHD5 header")
	}
	size := uint64(le.Uint32(b[12:16]))
	if size < 28 || size > uint64(len(b)) {
		return a, fmt.Errorf("invalid BHD5 declared size")
	}
	b = b[:size]
	a.data = b
	n, off, salt := uint64(le.Uint32(b[16:20])), uint64(le.Uint32(b[20:24])), uint64(le.Uint32(b[24:28]))
	if n > 1000000 || off < 28 || salt > off-28 {
		return a, fmt.Errorf("invalid BHD5 bucket header")
	}
	buckets, e := span(b, off, n*8)
	if e != nil {
		return a, e
	}
	var total uint64
	for i := uint64(0); i < n; i++ {
		q := buckets[i*8:]
		cnt, pos := uint64(le.Uint32(q)), uint64(le.Uint32(q[4:]))
		total += cnt
		if total > 4000000 {
			return a, fmt.Errorf("too many BHD5 entries")
		}
		h, e := span(b, pos, cnt*40)
		if e != nil {
			return a, e
		}
		for j := uint64(0); j < cnt; j++ {
			r := h[j*40:]
			hash := le.Uint64(r)
			if !wanted[hash] {
				continue
			}
			if _, ok := a.entries[hash]; ok {
				return a, fmt.Errorf("duplicate requested archive hash %016x", hash)
			}
			a.entries[hash] = packedEntry{le.Uint64(r[16:]), uint64(le.Uint32(r[8:])), uint64(le.Uint32(r[12:])), le.Uint64(r[32:])}
		}
	}
	return a, nil
}
func (a archiveIndex) readEntry(r io.ReaderAt, length uint64, ent packedEntry) ([]byte, error) {
	if ent.padded == 0 || ent.padded > maxSize || ent.size > ent.padded || ent.offset > length || ent.padded > length-ent.offset || ent.offset > 1<<63-1 {
		return nil, fmt.Errorf("invalid packed entry range")
	}
	b := make([]byte, int(ent.padded))
	if _, e := r.ReadAt(b, int64(ent.offset)); e != nil {
		return nil, e
	}
	if ent.keyOffset != 0 {
		k, e := span(a.data, ent.keyOffset, 20)
		if e != nil {
			return nil, e
		}
		n := uint64(le.Uint32(k[16:]))
		if n > 100000 {
			return nil, fmt.Errorf("too many AES ranges")
		}
		ranges, e := span(a.data, ent.keyOffset+20, n*16)
		if e != nil {
			return nil, e
		}
		c, e := aes.NewCipher(k[:16])
		if e != nil {
			return nil, e
		}
		for i := uint64(0); i < n; i++ {
			q := ranges[i*16:]
			s, t := le.Uint64(q), le.Uint64(q[8:])
			if s == ^uint64(0) || t == ^uint64(0) || s == t {
				continue
			}
			if s > t || t > uint64(len(b)) || (t-s)%16 != 0 {
				return nil, fmt.Errorf("invalid AES range")
			}
			for j := s; j < t; j += 16 {
				c.Decrypt(b[j:j+16], b[j:j+16])
			}
		}
	}
	// DCX has its own compressed length. Keep padded bytes if no usable unpadded length.
	if ent.size != 0 {
		b = b[:ent.size]
	}
	return b, nil
}
func openPackedIndex(root, stem string, wanted map[uint64]bool) (archiveIndex, error) {
	b, e := readFile(filepath.Join(root, stem+".bhd"))
	if e != nil {
		return archiveIndex{}, e
	}
	k, e := parseArchiveKey(archiveKeys[stem])
	if e != nil {
		return archiveIndex{}, e
	}
	b, e = decodeIndex(b, k)
	if e != nil {
		return archiveIndex{}, e
	}
	return parseIndex(b, wanted)
}

type packedMessage struct {
	data   []byte
	source string
}

func packedMessages(root string, missing []string) (map[string]packedMessage, []string) {
	out := map[string]packedMessage{}
	var failures []string
	want := map[uint64]string{}
	for _, s := range missing {
		for _, ext := range []string{".msgbnd.dcx", ".msgbnd"} {
			want[archiveHash("/msg/engus/"+s+ext)] = s
		}
	}
	for _, archive := range archiveOrder {
		wanted := map[uint64]bool{}
		for h, s := range want {
			if _, ok := out[s]; !ok {
				wanted[h] = true
			}
		}
		if len(wanted) == 0 {
			break
		}
		bhd, bdt := filepath.Join(root, archive+".bhd"), filepath.Join(root, archive+".bdt")
		if !regularFile(bhd) && !regularFile(bdt) {
			continue
		}
		if !regularFile(bhd) || !regularFile(bdt) {
			failures = append(failures, archive+": incomplete BHD/BDT pair")
			continue
		}
		a, e := openPackedIndex(root, archive, wanted)
		if e != nil {
			failures = append(failures, archive+": "+e.Error())
			continue
		}
		if len(a.entries) == 0 {
			continue
		}
		f, e := os.Open(bdt)
		if e != nil {
			failures = append(failures, archive+": "+e.Error())
			continue
		}
		st, e := f.Stat()
		if e != nil {
			f.Close()
			failures = append(failures, archive+": "+e.Error())
			continue
		}
		// Deterministic extension precedence, same as loose discovery.
		for _, s := range missing {
			if _, ok := out[s]; ok {
				continue
			}
			for _, ext := range []string{".msgbnd.dcx", ".msgbnd"} {
				p := "/msg/engus/" + s + ext
				ent, ok := a.entries[archiveHash(p)]
				if !ok {
					continue
				}
				b, e := a.readEntry(f, uint64(st.Size()), ent)
				if e != nil {
					failures = append(failures, archive+p+": "+e.Error())
					continue
				}
				if len(b) < 4 || (string(b[:4]) != "DCX\x00" && string(b[:4]) != "BND4") {
					failures = append(failures, archive+p+": unexpected resource magic")
					continue
				}
				out[s] = packedMessage{b, archive + ".bdt:" + p}
				break
			}
		}
		f.Close()
	}
	return out, failures
}
