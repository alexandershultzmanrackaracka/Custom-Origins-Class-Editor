package main
import("os"; "testing"; "strings")
func TestReleaseExample(t *testing.T){b,e:=os.ReadFile("../../CustomOriginsProbe.ini");if e!=nil{t.Fatal(e)};d,r,e:=importINI(b);if e!=nil||len(r)!=1||r[0].Values["Name"]!="Cool Mage"{t.Fatal(r,e)};out,e:=mergedINI(d,r,nil);if e!=nil{t.Fatal(e)};_,rr,e:=importINI(iniBytes(out));if e!=nil||!equalRoster(r,rr){t.Fatal(e)};if strings.Contains(out,"VisibleOrigins="){t.Fatal("obsolete switch")}}
