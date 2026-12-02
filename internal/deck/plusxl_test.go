package deck

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func TestPlusXLInputs(t *testing.T) {
	d := attached(PlusXL)
	if err := d.SetKey(35, true); err != nil { t.Fatal(err) }
	r := <-d.In()
	if binary.LittleEndian.Uint16(r[2:]) != 36 || r[39] != 1 { t.Fatalf("key report %x", r[:40]) }
	if d.SetKey(36, true) == nil { t.Fatal("accepted key 36") }
	if err := d.PressDial(5, true); err != nil { t.Fatal(err) }
	r = <-d.In()
	if r[2] != 7 || r[10] != 1 { t.Fatalf("dial report %x", r[:11]) }
	if err := d.RotateDial(5, -3); err != nil { t.Fatal(err) }
	r = <-d.In()
	if r[4] != 1 || r[10] != 253 { t.Fatalf("rotation %x", r[:11]) }
	if d.PressDial(6, true) == nil { t.Fatal("accepted dial 6") }
	for _, tc := range []struct{ kind uint8; length uint16 }{{TouchShort,16},{TouchLong,10},{TouchDrag,14}} {
		if err := d.Touch(tc.kind, 1199, 99, 1000, 20); err != nil { t.Fatal(err) }
		r = <-d.In()
		if binary.LittleEndian.Uint16(r[2:]) != tc.length || binary.LittleEndian.Uint16(r[6:]) != 1199 { t.Fatalf("touch %x", r[:20]) }
	}
	if d.Touch(TouchShort,1200,0,0,0) == nil { t.Fatal("accepted out-of-bounds touch") }
}

func TestPlusXLWindow(t *testing.T) {
	d := attached(PlusXL)
	src := image.NewRGBA(image.Rect(0,0,100,1200))
	for y:=0; y<1200; y++ { for x:=0; x<100; x++ { src.Set(x,y,color.RGBA{R:240,A:255}) } }
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf,src,nil); err != nil { t.Fatal(err) }
	data := buf.Bytes()
	for part:=0; len(data)>0; part++ {
		n:=min(len(data),outputReportSize-chunkHeader)
		d.Out(0,screenChunk(uint16(part),n==len(data),data[:n]))
		data=data[n:]
	}
	got:=d.Strip()
	if got.Bounds().Dx()!=1200 || got.Bounds().Dy()!=100 || got.RGBAAt(1199,99).R<220 { t.Fatal("window not restored") }
}

func TestPlusXLRotation(t *testing.T) {
	src:=image.NewRGBA(image.Rect(0,0,2,3))
	src.Set(0,0,color.RGBA{R:255,A:255})
	got:=clockwise(src)
	if got.Bounds().Dx()!=3 || got.Bounds().Dy()!=2 || got.At(2,0)!=(color.RGBA{R:255,A:255}) { t.Fatal("wrong orientation") }
}

func TestPlusXLSleep(t *testing.T) {
	d:=New(PlusXL)
	d.setFeature([]byte{3,0x0d,60,0,0,0})
	r,ok:=d.featureReport(0x0a)
	if !ok || r[1]!=4 || binary.LittleEndian.Uint32(r[2:])!=60 { t.Fatalf("sleep %x",r) }
}
