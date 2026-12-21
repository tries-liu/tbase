package pdfx

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
)

// PageImage returns the picture a page is a scan of, when it has one: the
// largest image XObject the page draws. Text-only pages return false.
func (d *Document) PageImage(page int) (image.Image, bool) {
	if page < 1 || page > len(d.Pages) {
		return nil, false
	}
	p := d.Pages[page-1]

	res, _ := d.resolve(p.dict["Resources"]).(Dict)
	if res == nil {
		return nil, false
	}
	xobjs, _ := d.resolve(res["XObject"]).(Dict)
	if xobjs == nil {
		return nil, false
	}

	var best image.Image
	bestArea := 0
	for _, ref := range xobjs {
		st, ok := d.resolve(ref).(*Stream)
		if !ok {
			continue
		}
		if t, _ := d.resolve(st.Dict["Subtype"]).(Name); t != "Image" {
			continue
		}
		w := int(number(d.resolve(st.Dict["Width"])))
		h := int(number(d.resolve(st.Dict["Height"])))
		if w*h <= bestArea {
			continue
		}
		img, err := d.decodeImage(st)
		if err != nil || img == nil {
			continue
		}
		best, bestArea = img, w*h
	}
	return best, best != nil
}

// decodeImage turns an image XObject into pixels for the two filters PDFs use
// for scans: DCTDecode (JPEG) and FlateDecode of 8-bit gray or RGB samples.
func (d *Document) decodeImage(st *Stream) (image.Image, error) {
	filter := d.resolve(st.Dict["Filter"])
	name := Name("")
	if n, ok := filter.(Name); ok {
		name = n
	}
	switch name {
	case "DCTDecode", "DCT":
		return jpeg.Decode(bytes.NewReader(st.Raw))
	case "FlateDecode", "Fl", "":
		data, err := d.decodeStream(st)
		if err != nil {
			return nil, err
		}
		return samplesToImage(st, data, d)
	}
	return nil, errors.New("不支持的图片编码")
}

// samplesToImage builds an image from raw samples described by the stream's
// dictionary: 8 bits per component, DeviceGray or DeviceRGB.
func samplesToImage(st *Stream, data []byte, d *Document) (image.Image, error) {
	w := int(number(d.resolve(st.Dict["Width"])))
	h := int(number(d.resolve(st.Dict["Height"])))
	if w <= 0 || h <= 0 || w*h > 40_000_000 {
		return nil, errors.New("图片尺寸不合理")
	}
	bpc := int(number(d.resolve(st.Dict["BitsPerComponent"])))
	if bpc != 8 {
		return nil, errors.New("只支持 8 位色深的图片")
	}
	cs, _ := d.resolve(st.Dict["ColorSpace"]).(Name)
	channels := 3
	switch cs {
	case "DeviceGray", "G":
		channels = 1
	case "DeviceRGB", "RGB":
		channels = 3
	case "DeviceCMYK", "CMYK":
		return nil, errors.New("暂不支持 CMYK 图片")
	default:
		if cs == "" {
			channels = 3
		} else {
			return nil, errors.New("暂不支持这种颜色空间")
		}
	}
	need := w * h * channels
	if len(data) < need {
		return nil, errors.New("图片数据不完整")
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		var r, g, b uint8
		if channels == 1 {
			v := data[i]
			r, g, b = v, v, v
		} else {
			r, g, b = data[i*3], data[i*3+1], data[i*3+2]
		}
		img.Pix[i*4] = r
		img.Pix[i*4+1] = g
		img.Pix[i*4+2] = b
		img.Pix[i*4+3] = 0xFF
	}
	return img, nil
}
