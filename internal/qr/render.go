// SPDX-License-Identifier: Apache-2.0

package qr

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"github.com/makiuchi-d/gozxing/qrcode/decoder"
	"github.com/makiuchi-d/gozxing/qrcode/encoder"
)

// MinContrast is how far a module has to stand out from the ground behind
// it. It is the page's own number, WCAG 2.2's non text 3:1 floor, see
// apps/site/app/utils/qr/style.ts.
const MinContrast = 3

// finderSize is the edge of a finder pattern in modules.
const finderSize = 7

// ErrUnreadable is a drawn code that does not read back as its text at any
// error correction level. The page refuses to show such a code and so does
// this package.
var ErrUnreadable = errors.New("the code does not read back")

// Level is the error correction level, by the standard's own letters.
type Level string

// levels is the order a repair raises the level in.
var levels = []Level{"L", "M", "Q", "H"}

// Result is a drawn code.
type Result struct {
	// Image is the raster, straight alpha. A transparent background is fully
	// transparent pixels.
	Image *image.NRGBA
	// Level is the level the code was finally encoded at.
	Level Level
	// Adjusted says what the repair changed. Empty when the first try read
	// back.
	Adjusted []string
	// Kind is the kind of the configuration the code was drawn from.
	Kind string

	size   int
	dark   []bool
	style  Style
	fg, bg rgb
}

type rgb struct{ r, g, b uint8 }

var hexColour = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// parseHex reads #rgb or #rrggbb.
func parseHex(value string) (rgb, bool) {
	if !hexColour.MatchString(value) {
		return rgb{}, false
	}
	text := value[1:]
	if len(text) == 3 {
		text = string([]byte{text[0], text[0], text[1], text[1], text[2], text[2]})
	}
	n, err := strconv.ParseUint(text, 16, 32)
	if err != nil {
		return rgb{}, false
	}
	return rgb{uint8(n >> 16 & 0xff), uint8(n >> 8 & 0xff), uint8(n & 0xff)}, true
}

func channel(v uint8) float64 {
	s := float64(v) / 255
	if s <= 0.03928 {
		return s / 12.92
	}
	return math.Pow((s+0.055)/1.055, 2.4)
}

func luminance(c rgb) float64 {
	return 0.2126*channel(c.r) + 0.7152*channel(c.g) + 0.0722*channel(c.b)
}

func contrast(a, b rgb) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Render draws the code of a configuration and checks that it reads back as
// its text. A code that does not is repaired the way the page does it, by
// raising the error correction level, and refused when nothing is left to
// raise. A style the page refuses is refused here: a colour that does not
// parse, or modules that do not stand out from the ground.
func Render(cfg Config) (*Result, error) {
	if cfg.Text == "" {
		return nil, ErrEmpty
	}
	style := cfg.Style
	if style.Shape != ShapeSquare && style.Shape != ShapeRound {
		return nil, fmt.Errorf("%w: shape must be square or round", ErrInvalid)
	}
	fg, ok := parseHex(style.Foreground)
	if !ok {
		return nil, fmt.Errorf("%w: foreground is not a colour", ErrInvalid)
	}
	bg := rgb{0xff, 0xff, 0xff} // what a transparent code is printed on
	if style.Background != "" {
		if bg, ok = parseHex(style.Background); !ok {
			return nil, fmt.Errorf("%w: background is not a colour", ErrInvalid)
		}
	}
	if found := contrast(fg, bg); found < MinContrast {
		return nil, fmt.Errorf("%w: foreground has only %.1f:1 contrast against its ground, a scanner needs %d:1",
			ErrInvalid, found, MinContrast)
	}

	last := len(levels) - 1
	if cfg.MaxLevel != "" {
		last = slices.Index(levels, cfg.MaxLevel)
		if last < 1 {
			return nil, fmt.Errorf("%w: unknown highest error correction level", ErrInvalid)
		}
	}
	var adjusted []string
	for i := 1; i <= last; i++ { // start at M, the page's default
		level := levels[i]
		size, dark, err := encode(cfg.Text, level)
		if err != nil {
			return nil, err
		}
		r := &Result{Level: level, Kind: cfg.Kind, size: size, dark: dark, style: style, fg: fg, bg: bg, Adjusted: adjusted}
		r.Image = r.paint()
		if r.decodes(cfg.Text) {
			return r, nil
		}
		if i < last {
			adjusted = append(adjusted, "the error correction was raised to "+string(levels[i+1])+" because the code did not read back")
		}
	}
	return nil, ErrUnreadable
}

func ecLevel(level Level) decoder.ErrorCorrectionLevel {
	switch level {
	case "L":
		return decoder.ErrorCorrectionLevel_L
	case "Q":
		return decoder.ErrorCorrectionLevel_Q
	case "H":
		return decoder.ErrorCorrectionLevel_H
	default:
		return decoder.ErrorCorrectionLevel_M
	}
}

// encode turns text into a module matrix. The library's default byte mode
// encoding is UTF-8 and, with no encoding hint, it writes no ECI header. That
// is what the page's encoder does, so both carry the same bytes.
func encode(text string, level Level) (int, []bool, error) {
	code, err := encoder.Encoder_encode(text, ecLevel(level), nil)
	if err != nil {
		return 0, nil, fmt.Errorf("%w: the text does not fit in a code", ErrInvalid)
	}
	m := code.GetMatrix()
	size := m.GetWidth()
	dark := make([]bool, size*size)
	for y := range size {
		for x := range size {
			dark[y*size+x] = m.Get(x, y) == 1
		}
	}
	return size, dark, nil
}

func (r *Result) isDark(x, y int) bool {
	if x < 0 || y < 0 || x >= r.size || y >= r.size {
		return false
	}
	return r.dark[y*r.size+x]
}

// inFinder reports whether a module belongs to one of the three finder
// patterns, which stay square whatever the shape is.
func inFinder(size, x, y int) bool {
	if x >= finderSize && y >= finderSize && x < size-finderSize && y < size-finderSize {
		return false
	}
	return (x < finderSize && y < finderSize) ||
		(x >= size-finderSize && y < finderSize) ||
		(x < finderSize && y >= size-finderSize)
}

// paint draws the matrix on a raster, module by module, the way
// apps/site/app/utils/qr/render.ts does.
func (r *Result) paint() *image.NRGBA {
	side := (r.size + 2*quietZone) * modulePixels
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	if r.style.Background != "" {
		bg := color.NRGBA{r.bg.r, r.bg.g, r.bg.b, 255}
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = bg.R, bg.G, bg.B, bg.A
		}
	}
	fg := color.NRGBA{r.fg.r, r.fg.g, r.fg.b, 255}
	offset := quietZone * modulePixels
	for y := range r.size {
		for x := range r.size {
			if !r.isDark(x, y) {
				continue
			}
			px, py := offset+x*modulePixels, offset+y*modulePixels
			if r.style.Shape == ShapeRound && !inFinder(r.size, x, y) {
				disc(img, px, py, modulePixels, fg)
			} else {
				square(img, px, py, modulePixels, fg)
			}
		}
	}
	return img
}

func square(img *image.NRGBA, x0, y0, size int, c color.NRGBA) {
	for y := y0; y < y0+size; y++ {
		for x := x0; x < x0+size; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
}

// disc draws a circle inscribed in one module's square.
func disc(img *image.NRGBA, x0, y0, size int, c color.NRGBA) {
	radius := float64(size) / 2
	centre := radius - 0.5
	for dy := range size {
		for dx := range size {
			x, y := float64(dx)-centre, float64(dy)-centre
			if x*x+y*y <= radius*radius {
				img.SetNRGBA(x0+dx, y0+dy, c)
			}
		}
	}
}

// decodes reports whether the raster reads back as exactly text. A decode
// that succeeds but returns something else counts as a failure.
func (r *Result) decodes(text string) bool {
	got, err := Decode(r.Image)
	return err == nil && got == text
}

// flatten puts an image on white. A transparent ground is a real option, and
// a decoder reading raw alpha would see a transparent module as dark and
// pass a code that is invisible on paper.
func flatten(img image.Image) *image.Gray {
	b := img.Bounds()
	out := image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := range b.Dy() {
		for x := range b.Dx() {
			c, _ := color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA) // NRGBAModel always returns an NRGBA
			a := float64(c.A) / 255
			over := func(v uint8) float64 { return float64(v)*a + 255*(1-a) }
			l := 0.299*over(c.R) + 0.587*over(c.G) + 0.114*over(c.B)
			out.SetGray(x, y, color.Gray{uint8(math.Round(l))})
		}
	}
	return out
}

// Decode reads the QR code in an image and returns its text. It is the
// check Render ends with, and the one the agreement test applies to the
// output of both renderers.
func Decode(img image.Image) (string, error) {
	bitmap, err := gozxing.NewBinaryBitmap(gozxing.NewHybridBinarizer(gozxing.NewLuminanceSourceFromImage(flatten(img))))
	if err != nil {
		return "", fmt.Errorf("read image: %w", err)
	}
	// The bytes are UTF-8 by contract, like the page's decoder reads them.
	// Without the hint the library guesses a charset, and guesses Shift_JIS
	// for some mixed text.
	hints := map[gozxing.DecodeHintType]any{
		gozxing.DecodeHintType_TRY_HARDER:    true,
		gozxing.DecodeHintType_CHARACTER_SET: "UTF-8",
	}
	res, err := qrcode.NewQRCodeReader().Decode(bitmap, hints)
	if err != nil {
		return "", fmt.Errorf("decode: %w", err)
	}
	return res.GetText(), nil
}

// PNG encodes the raster as a PNG file.
func (r *Result) PNG() ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, r.Image); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}
	return buf.Bytes(), nil
}

// SVG draws the matrix as vectors, one module is one user unit. It is a
// second drawing of the grid, built from the matrix and not from the raster,
// in the same shape apps/site/app/utils/qr/export.ts writes.
func (r *Result) SVG() string {
	side := r.size + 2*quietZone
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" shape-rendering="crispEdges" role="img">`+"\n",
		side, side, side, side)
	if r.style.Background != "" {
		fmt.Fprintf(&b, `  <rect width="%d" height="%d" fill="%s"/>`+"\n", side, side, r.style.Background)
	}
	fmt.Fprintf(&b, `  <g fill="%s">`+"\n", r.style.Foreground)
	for y := range r.size {
		for x := range r.size {
			if !r.isDark(x, y) {
				continue
			}
			px, py := x+quietZone, y+quietZone
			if r.style.Shape == ShapeRound && !inFinder(r.size, x, y) {
				fmt.Fprintf(&b, `    <circle cx="%g" cy="%g" r="0.5"/>`+"\n", float64(px)+0.5, float64(py)+0.5)
			} else {
				fmt.Fprintf(&b, `    <rect x="%d" y="%d" width="1" height="1"/>`+"\n", px, py)
			}
		}
	}
	b.WriteString("  </g>\n</svg>\n")
	return b.String()
}
