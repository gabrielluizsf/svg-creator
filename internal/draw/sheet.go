package draw

import (
	"image"
	"image/draw"
)

// Sheet is the preview: the drawing large, and on the right small, on white
// and on dark, where weak shapes and lost contrast show.
func (d Drawing) Sheet() *image.NRGBA {
	white, dark := Color{255, 255, 255}, Color{24, 26, 32}
	const big = 640
	size := func(long int) int { // the width that makes the longer side long
		return max(int(float64(long)*d.W/max(d.W, d.H)), 1)
	}
	main := d.Render(size(big), white)
	b := main.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx()+160, max(b.Dy(), 400)))
	fill := func(r image.Rectangle, c Color) {
		draw.Draw(out, r, image.NewUniform(rgba{c}), image.Point{}, draw.Src)
	}
	fill(out.Bounds(), white)
	draw.Draw(out, b, main, image.Point{}, draw.Src)
	half := out.Bounds().Dy() / 2
	for i, back := range []Color{white, dark} {
		fill(image.Rect(b.Dx(), i*half, out.Bounds().Dx(), (i+1)*half), back)
		y := i*half + 16
		for _, long := range []int{128, 32} {
			small := d.Render(size(long), back)
			at := small.Bounds().Add(image.Pt(b.Dx()+16, y))
			draw.Draw(out, at, small, image.Point{}, draw.Src)
			y += long + 12
		}
	}
	return out
}

// rgba lets a Color be used by the image package.
type rgba struct{ Color }

func (c rgba) RGBA() (r, g, b, a uint32) {
	return uint32(c.R) * 257, uint32(c.G) * 257, uint32(c.B) * 257, 0xffff
}
