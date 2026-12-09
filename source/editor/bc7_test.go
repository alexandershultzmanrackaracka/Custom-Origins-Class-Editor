package main

import (
	"encoding/base64"
	"image"
	"os"
	"testing"
)

func TestBC7Reference(t *testing.T) {
	p := os.Getenv("BC7_TEST")
	if p == "" {
		t.Skip("BC7_TEST unset")
	}
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	if len(b)%80 != 0 {
		t.Fatal("fixture length")
	}
	for i := 0; i < len(b); i += 80 {
		px := decodeBC7(b[i : i+16])
		for j, v := range px {
			want := b[i+16+j*4 : i+20+j*4]
			if v.R != want[0] || v.G != want[1] || v.B != want[2] || v.A != want[3] {
				t.Fatalf("block %d mode byte %02x pixel %d got %v want %v", i/80, b[i], j, v, want)
			}
		}
	}
	t.Logf("matched %d reference blocks", len(b)/80)
}
func TestMissingIconCatalog(t *testing.T) {
	p := payload{Rows: []record{{Name: "Sword", Icon: 10000}, {Name: "Sword duplicate", Icon: 10000}, {Name: "Shield", Icon: 10001}, {Name: "No icon", Icon: 65535}}}
	collectIcons(t.TempDir(), &p)
	if p.MissingIcons != 2 || len(p.Icons) != 0 || len(p.IconWarnings) == 0 {
		t.Fatal(p)
	}
}

func TestBC7Modes(t *testing.T) {
	for _, s := range []string{"Qy9ZUwKmYO78LBsZA784RpUeUf+tKTn/pSVB/6wYp/+tKTn/lR5R/5QAc/+2Ibv/ojRx/5QAY/+kEJb/tiG7/6I0cf+fJm3/qU14/6QQlv8=", "Gh3s8OSatLL3mm23YGlNL5afqf+4q4X/uKuF/72Mo/+tp5H/dpPL/6N4qP+9jKP/o6Oc/9ehnv9sTbP/hmGu/2xNs//xtZn/vYyj/zgkvf8=", "fLV2cSBgPU3jjtvFKqOnZtY7h//Wek7/1gC9/9a1GP8YShD/hMDf/zQoQv+Mpe//Jjoo/3P3vf8mOij/e9zN/0IYWv9z973/Qhha/3P3vf8=", "+BU3pBNdtfoF80DW6kthBIvpg/9vuKj/SmNz/09/Wf9Pf1n/U4bO/4vpg/9KY3P/SmNz/4vpg/9Ths7/SmNz/0hWgP9KY3P/i+mD/4vpg/8=", "kBLORbEX7HREk/huIHdqdpScpVOEWsZTjYCzBIRaxlOGY8EqlJylKpScpQSSk6p5hFrGKoZjwXmSk6oqiW29KoZjwVOLdrgqiW29eY2As1M=", "oIhD6HzuwKhZap0v51vHmRBDz0IOQzrPD1droRBqz0IPap5wD1eecA5DOs8PQ2uhD2proQ5DOs8QMM9CDmo6zw5DOs8PV55wD0OecA9Xa6E=", "wOw1AzPk6SSYV2ME/2l/S7E+Sb6wTZWJsEh4nbFBV7SxOzvIsEVpp7E+Sb6yMgzormDySK5g8kiwTZWJsEVpp65g8kiwSHidr1S1c7E+Sb4=", "gCalcdADOvCulxPc68Z7x6amBCxpUZ0uHO/vdaaDVDEc7+91pqYELKZfpzcc7+91poNUMRzv73Uc7+91pl+nNxzv73WmpgQspl+nN2lRnS4="} {
		b, e := base64.StdEncoding.DecodeString(s)
		if e != nil {
			t.Fatal(e)
		}
		d := make([]byte, 164)
		copy(d, "DDS ")
		le.PutUint32(d[4:], 124)
		le.PutUint32(d[12:], 4)
		le.PutUint32(d[16:], 4)
		copy(d[84:], "DX10")
		le.PutUint32(d[128:], 98)
		copy(d[148:], b[:16])
		im, e := decodeDDSTile(d, image.Rect(0, 0, 4, 4))
		if e != nil {
			t.Fatal(e)
		}
		if string(im.Pix) != string(b[16:]) {
			t.Fatalf("mode block %x mismatch", b[:16])
		}
	}
}
