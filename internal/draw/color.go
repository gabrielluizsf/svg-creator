// Package draw holds a finished drawing and turns it into SVG or pixels.
package draw

import (
	"fmt"
	"math"
	"strconv"
)

// Color is an opaque sRGB color.
type Color struct{ R, G, B uint8 }

func (c Color) String() string { return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B) }

// ParseColor reads #RGB or #RRGGBB.
func ParseColor(s string) (Color, error) {
	if len(s) == 4 && s[0] == '#' {
		s = string([]byte{'#', s[1], s[1], s[2], s[2], s[3], s[3]})
	}
	if len(s) == 7 && s[0] == '#' {
		if v, err := strconv.ParseUint(s[1:], 16, 32); err == nil {
			return Color{uint8(v >> 16), uint8(v >> 8), uint8(v)}, nil
		}
	}
	return Color{}, fmt.Errorf("%q is not a color like #E8743B", s)
}

// Lab is a color in OKLab, where equal distances look equally different.
type Lab struct{ L, A, B float64 }

// Lab converts the color.
func (c Color) Lab() Lab {
	r, g, b := toLinear(c.R), toLinear(c.G), toLinear(c.B)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return Lab{
		0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

// Color converts back, clamping what a screen cannot show.
func (q Lab) Color() Color {
	l := cube(q.L + 0.3963377774*q.A + 0.2158037573*q.B)
	m := cube(q.L - 0.1055613458*q.A - 0.0638541728*q.B)
	s := cube(q.L - 0.0894841775*q.A - 1.2914855480*q.B)
	return Color{
		fromLinear(4.0767416621*l - 3.3077115913*m + 0.2309699292*s),
		fromLinear(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s),
		fromLinear(-0.0041960863*l - 0.7034186147*m + 1.7076147010*s),
	}
}

// Lighten changes how light the color is, by -1 to 1, keeping its hue.
func (c Color) Lighten(by float64) Color {
	q := c.Lab()
	was := q.L
	q.L = math.Min(math.Max(q.L+by, 0), 1)
	if by > 0 && q.L > 0.9 && was < 1 { // near white there is little room for hue
		fade := (1 - q.L) / (1 - was)
		q.A, q.B = q.A*fade, q.B*fade
	}
	return q.Color()
}

// Distance is 0 for equal colors and about 1 from black to white.
func Distance(a, b Color) float64 {
	p, q := a.Lab(), b.Lab()
	return math.Sqrt((p.L-q.L)*(p.L-q.L) + (p.A-q.A)*(p.A-q.A) + (p.B-q.B)*(p.B-q.B))
}

func cube(v float64) float64 { return v * v * v }

func toLinear(v uint8) float64 {
	x := float64(v) / 255
	if x <= 0.04045 {
		return x / 12.92
	}
	return math.Pow((x+0.055)/1.055, 2.4)
}

func fromLinear(x float64) uint8 {
	if x <= 0.0031308 {
		x *= 12.92
	} else {
		x = 1.055*math.Pow(x, 1/2.4) - 0.055
	}
	return uint8(math.Round(math.Min(math.Max(x, 0), 1) * 255))
}
