package vapp

import (
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
)

// readStat reports whether path exists and is a regular file.
func readStat(path string) (bool, error) {
	st, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return !st.IsDir(), nil
}

// loadAppIcon reads appicon.png beside the program, if the user put one there.
// The placeholder vector icon is used until then.
func loadAppIcon() *gfx.Bitmap {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	path := filepath.Join(filepath.Dir(exe), "appicon.png")
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil
	}
	b := toVivaBitmap(img)
	return &b
}

// toVivaBitmap converts a picture to the premultiplied BGRA bitmap Viva draws.
func toVivaBitmap(img image.Image) gfx.Bitmap {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	out := gfx.Bitmap{Width: w, Height: h, Stride: w * 4, Pix: make([]byte, w*h*4), ID: 1, Version: 1}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			i := y*out.Stride + x*4
			out.Pix[i+0] = byte(bl >> 8)
			out.Pix[i+1] = byte(g >> 8)
			out.Pix[i+2] = byte(r >> 8)
			out.Pix[i+3] = byte(a >> 8)
		}
	}
	return out
}

// loadImageFile reads a picture file into the bitmap Viva draws.
func loadImageFile(path string) (gfx.Bitmap, bool) {
	f, err := os.Open(path)
	if err != nil {
		return gfx.Bitmap{}, false
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return gfx.Bitmap{}, false
	}
	return toVivaBitmap(img), true
}

// fileModTime is the modification time a cached preview keyed by path uses;
// a missing file yields the zero time so the cache still holds one entry.
func fileModTime(path string) time.Time {
	st, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return st.ModTime()
}

// windowIcon returns the icon the taskbar and Alt+Tab show: straight RGBA
// pixels from appicon.png, plus the .ico beside the program for Windows.
func windowIcon() app.WindowIcon {
	exe, err := os.Executable()
	if err != nil {
		return app.WindowIcon{}
	}
	dir := filepath.Dir(exe)

	var out app.WindowIcon
	if ico := filepath.Join(dir, "appicon.ico"); fileExists(ico) {
		out.ResourcePath = ico
	}
	f, err := os.Open(filepath.Join(dir, "appicon.png"))
	if err != nil {
		return out
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return out
	}
	b := img.Bounds()
	rgba := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}
	out.Size = b.Dx()
	out.RGBA = rgba.Pix
	return out
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
