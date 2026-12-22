// Command appicon draws tbase's application icon: a note page on a blue-violet
// tile, carrying a T-shaped knowledge tree (T for Tries).
//
//	go run ./tools/appicon            # writes appicon.png and appicon.ico
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const big = 1024 // drawing canvas; every output size is a downscale of this

func main() {
	canvas := image.NewNRGBA(image.Rect(0, 0, big, big))
	drawIcon(canvas)

	writePNG("appicon.png", downscale(canvas, 256))
	writePNG("appicon-raw.png", canvas)
	if err := writeICO("appicon.ico", canvas, []int{16, 24, 32, 48, 64, 128, 256}); err != nil {
		panic(err)
	}
}

func writePNG(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}

// writeICO writes a PNG-compressed icon with one entry per size.
func writeICO(path string, canvas *image.NRGBA, sizes []int) error {
	var payloads [][]byte
	for _, s := range sizes {
		var buf bytes.Buffer
		if err := png.Encode(&buf, downscale(canvas, s)); err != nil {
			return err
		}
		payloads = append(payloads, buf.Bytes())
	}

	var out bytes.Buffer
	binary.Write(&out, binary.LittleEndian, uint16(0)) // reserved
	binary.Write(&out, binary.LittleEndian, uint16(1)) // type: icon
	binary.Write(&out, binary.LittleEndian, uint16(len(sizes)))

	offset := 6 + 16*len(sizes)
	for i, s := range sizes {
		dim := byte(s)
		if s >= 256 {
			dim = 0
		}
		out.WriteByte(dim)                                  // width
		out.WriteByte(dim)                                  // height
		out.WriteByte(0)                                    // palette
		out.WriteByte(0)                                    // reserved
		binary.Write(&out, binary.LittleEndian, uint16(1))  // planes
		binary.Write(&out, binary.LittleEndian, uint16(32)) // bpp
		binary.Write(&out, binary.LittleEndian, uint32(len(payloads[i])))
		binary.Write(&out, binary.LittleEndian, uint32(offset))
		offset += len(payloads[i])
	}
	for _, p := range payloads {
		out.Write(p)
	}
	return os.WriteFile(path, out.Bytes(), 0o644)
}

// downscale averages big blocks of the canvas, which doubles as anti-aliasing.
func downscale(src *image.NRGBA, size int) *image.NRGBA {
	factor := big / size
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var r, g, b, a, n uint32
			for dy := 0; dy < factor; dy++ {
				for dx := 0; dx < factor; dx++ {
					c := src.NRGBAAt(x*factor+dx, y*factor+dy)
					r += uint32(c.R)
					g += uint32(c.G)
					b += uint32(c.B)
					a += uint32(c.A)
					n++
				}
			}
			dst.SetNRGBA(x, y, color.NRGBA{uint8(r / n), uint8(g / n), uint8(b / n), uint8(a / n)})
		}
	}
	return dst
}

// ---------- drawing ----------

type rgba struct{ r, g, b float64 }

func (c rgba) mix(o rgba, t float64) rgba {
	return rgba{c.r + (o.r-c.r)*t, c.g + (o.g-c.g)*t, c.b + (o.b-c.b)*t}
}

func drawIcon(img *image.NRGBA) {
	bgTop := rgba{0x1E, 0x5F, 0xD6}
	bgBottom := rgba{0x7B, 0x3F, 0xDC}

	// tile: rounded square with a vertical gradient
	roundedRect(img, 0, 0, big, big, 236, func(x, y float64) (rgba, bool) {
		t := (y / big) * 0.9
		return bgTop.mix(bgBottom, t), true
	})

	// soft light from top-left, so the tile does not look flat
	for y := 0; y < big; y++ {
		for x := 0; x < big; x++ {
			dx := (float64(x) - 260) / 760
			dy := (float64(y) - 210) / 760
			d := math.Sqrt(dx*dx + dy*dy)
			if d >= 1 {
				continue
			}
			blend(img, x, y, rgba{255, 255, 255}, (1-d)*(1-d)*0.14)
		}
	}

	// page shadow
	for i := 0; i < 26; i++ {
		closed := 1 - float64(i)/26
		roundedRect(img, 252+float64(i), 226+float64(i), 776+float64(i), 826+float64(i), 78,
			solid(rgba{13, 16, 42}, 0.02*closed))
	}

	// the note page
	pageTop := rgba{255, 255, 255}
	pageBottom := rgba{0xEA, 0xEE, 0xFA}
	roundedRect(img, 248, 208, 772, 812, 74, func(x, y float64) (rgba, bool) {
		return pageTop.mix(pageBottom, (y-208)/604), true
	})

	// folded corner: a darker flap across the page's top-right corner,
	// clipped to the page so it never spills onto the tile
	pageShape := func(x, y float64) bool { return insideRounded(x, y, 248, 208, 772, 812, 74) }
	triangleClip(img, 620, 208, 772, 208, 772, 360, rgba{0xD3, 0xDC, 0xEF}, pageShape)
	triangleClip(img, 620, 208, 772, 360, 690, 300, rgba{0xE3, 0xEA, 0xF7}, pageShape)

	// T trunk and arms, drawn as capsules with rounded caps
	ink := rgba{0x1B, 0x3F, 0xB8}
	accent := rgba{0x2F, 0x8B, 0xF0}

	// horizontal arm of the T
	capsule(img, 352, 348, 668, 348, 96, func(x, y float64) rgba { return ink })
	// vertical stem
	capsule(img, 510, 348, 510, 606, 96, func(x, y float64) rgba {
		return ink.mix(accent, (y-348)/258*0.55)
	})

	// knowledge nodes at the three ends
	node := func(cx, cy, r float64, c rgba) {
		for y := int(cy - r - 2); y <= int(cy+r+2); y++ {
			for x := int(cx - r - 2); x <= int(cx+r+2); x++ {
				d := math.Hypot(float64(x)-cx, float64(y)-cy)
				if d <= r {
					cover(img, x, y, c)
				}
			}
		}
	}
	node(352, 348, 40, accent)
	node(668, 348, 40, accent)
	node(510, 606, 46, accent)
	// white centres keep the nodes legible when the icon is tiny
	node(352, 348, 16, rgba{255, 255, 255})
	node(668, 348, 16, rgba{255, 255, 255})
	node(510, 606, 19, rgba{255, 255, 255})

	// two text lines under the tree, hinting at a page of notes
	lineInk := rgba{0xD5, 0xDC, 0xEC}
	capsule(img, 372, 700, 648, 700, 26, func(x, y float64) rgba { return lineInk })
	capsule(img, 372, 754, 566, 754, 26, func(x, y float64) rgba { return lineInk })
}

func solid(c rgba, a float64) func(x, y float64) (rgba, bool) {
	return func(x, y float64) (rgba, bool) { return c, true }
}

// roundedRect fills a rounded rectangle; inside(x,y) may vary the colour.
func roundedRect(img *image.NRGBA, x0, y0, x1, y1, r float64, inside func(x, y float64) (rgba, bool)) {
	for y := int(y0); y <= int(y1); y++ {
		for x := int(x0); x <= int(x1); x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			dx := math.Max(math.Max(x0+r-fx, fx-(x1-r)), 0)
			dy := math.Max(math.Max(y0+r-fy, fy-(y1-r)), 0)
			if math.Hypot(dx, dy) > r {
				continue
			}
			if c, ok := inside(fx, fy); ok {
				cover(img, x, y, c)
			}
		}
	}
}

// capsule fills the area within half-width w/2 of the segment (a,b).
func capsule(img *image.NRGBA, ax, ay, bx, by, w float64, shade func(x, y float64) rgba) {
	half := w / 2
	minX := int(math.Min(ax, bx) - half - 1)
	maxX := int(math.Max(ax, bx) + half + 1)
	minY := int(math.Min(ay, by) - half - 1)
	maxY := int(math.Max(ay, by) + half + 1)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if segDist(float64(x)+0.5, float64(y)+0.5, ax, ay, bx, by) <= half {
				cover(img, x, y, shade(float64(x), float64(y)))
			}
		}
	}
}

func segDist(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return math.Hypot(px-ax, py-ay)
	}
	t := ((px-ax)*dx + (py-ay)*dy) / l2
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

// insideRounded reports whether a point is inside a rounded rectangle.
func insideRounded(x, y, x0, y0, x1, y1, r float64) bool {
	dx := math.Max(math.Max(x0+r-x, x-(x1-r)), 0)
	dy := math.Max(math.Max(y0+r-y, y-(y1-r)), 0)
	return math.Hypot(dx, dy) <= r
}

// triangleClip fills a triangle with a solid colour, but only where clip says.
func triangleClip(img *image.NRGBA, ax, ay, bx, by, cx, cy float64, c rgba, clip func(x, y float64) bool) {
	minX := int(math.Min(ax, math.Min(bx, cx)))
	maxX := int(math.Max(ax, math.Max(bx, cx)))
	minY := int(math.Min(ay, math.Min(by, cy)))
	maxY := int(math.Max(ay, math.Max(by, cy)))
	sign := func(px, py, qx, qy, rx, ry float64) float64 {
		return (px-rx)*(qy-ry) - (qx-rx)*(py-ry)
	}
	d1 := sign(ax, ay, bx, by, cx, cy)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			a := sign(px, py, ax, ay, bx, by)
			b := sign(px, py, bx, by, cx, cy)
			cc := sign(px, py, cx, cy, ax, ay)
			inside := false
			if d1 >= 0 {
				inside = a >= 0 && b >= 0 && cc >= 0
			} else {
				inside = a <= 0 && b <= 0 && cc <= 0
			}
			if inside && clip(float64(x)+0.5, float64(y)+0.5) {
				cover(img, x, y, c)
			}
		}
	}
}

func set(img *image.NRGBA, x, y int, c rgba, a float64) {
	if !(image.Point{x, y}).In(img.Bounds()) {
		return
	}
	img.SetNRGBA(x, y, color.NRGBA{clamp8(c.r), clamp8(c.g), clamp8(c.b), clamp8(a * 255)})
}

func clamp8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

// blend draws c over the pixel with the given alpha, source-over.
func blend(img *image.NRGBA, x, y int, c rgba, a float64) {
	if a <= 0 {
		return
	}
	old := img.NRGBAAt(x, y)
	oa := float64(old.A) / 255
	na := a + oa*(1-a)
	if na <= 0 {
		return
	}
	r := (c.r*a + float64(old.R)*oa*(1-a)) / na
	g := (c.g*a + float64(old.G)*oa*(1-a)) / na
	b := (c.b*a + float64(old.B)*oa*(1-a)) / na
	set(img, x, y, rgba{r, g, b}, na)
}

// cover paints an opaque colour over a pixel.
func cover(img *image.NRGBA, x, y int, c rgba) {
	set(img, x, y, c, 1)
}
