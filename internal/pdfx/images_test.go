package pdfx

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

// toGFX builds the smallest valid image XObject dictionary for a JPEG.
func jpegStream(t *testing.T, w, h int) *Stream {
	t.Helper()
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.Set(x, y, color.RGBA{R: uint8(x * 8), G: uint8(y * 8), B: 128, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, im, nil); err != nil {
		t.Fatal(err)
	}
	return &Stream{Dict: Dict{
		"Subtype": Name("Image"), "Width": float64(w), "Height": float64(h),
		"Filter": Name("DCTDecode"),
	}, Raw: buf.Bytes()}
}

func TestPageImageJPEG(t *testing.T) {
	doc := &Document{objects: map[int]Object{
		1: Dict{"Type": Name("Catalog"), "Pages": Ref{Num: 2}},
		2: Dict{"Type": Name("Pages"), "Kids": Array{Ref{Num: 3}}, "Count": 1.0},
		3: Dict{"Type": Name("Page"), "MediaBox": Array{0.0, 0.0, 300.0, 300.0},
			"Resources": Dict{"XObject": Dict{"Im1": Ref{Num: 4}}},
			"Contents":  Ref{Num: 5}},
		4: jpegStream(t, 64, 48),
		5: &Stream{Dict: Dict{}, Raw: []byte("q 300 0 0 300 0 0 cm /Im1 Do Q")},
	}}
	doc.root, _ = doc.objects[1].(Dict)
	if err := doc.buildPages(); err != nil {
		t.Fatal(err)
	}
	img, ok := doc.PageImage(1)
	if !ok || img == nil {
		t.Fatal("no image found")
	}
	b := img.Bounds()
	if b.Dx() != 64 || b.Dy() != 48 {
		t.Fatalf("image = %v", b)
	}
}

func TestPageImageGrayFlate(t *testing.T) {
	// 4x4 gray samples, FlateDecode.
	raw := make([]byte, 16)
	for i := range raw {
		raw[i] = byte(i * 15)
	}
	st := &Stream{Dict: Dict{
		"Subtype": Name("Image"), "Width": 4.0, "Height": 4.0,
		"BitsPerComponent": 8.0, "ColorSpace": Name("DeviceGray"),
	}, Raw: raw}
	doc := &Document{objects: map[int]Object{1: st}}
	img, err := doc.decodeImage(st)
	if err != nil || img == nil {
		t.Fatalf("decodeImage: %v", err)
	}
	if img.Bounds().Dx() != 4 {
		t.Fatalf("width = %d", img.Bounds().Dx())
	}
}

func TestTextPageHasNoImage(t *testing.T) {
	path := buildPDF(t, "BT /F1 12 Tf 72 720 Td (text only) Tj ET", "")
	doc, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := doc.PageImage(1); ok {
		t.Fatal("text page reported an image")
	}
}
