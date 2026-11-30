package preview

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strconv"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// The story image's palette: the dark theme's values, fixed.
var (
	background      = color.RGBA{0x0e, 0x10, 0x20, 0xff}
	surface         = color.RGBA{0x17, 0x1a, 0x2e, 0xff}
	rule            = color.RGBA{0x1f, 0x22, 0x38, 0xff}
	foreground      = color.RGBA{0xff, 0xff, 0xff, 0xff}
	foregroundMuted = color.RGBA{0xa6, 0xaa, 0xc0, 0xff}
	accent          = color.RGBA{0xff, 0xc9, 0x3c, 0xff}
	accentInk       = color.RGBA{0x0e, 0x10, 0x20, 0xff}
)

const brand = "What The Flag"

// Render paints the card's preview in the locale and encodes it as a PNG. A name with a rune the embedded
// faces lack paints the dare without a name.
func Render(card Card, locale Locale) ([]byte, error) {
	t := textsFor(locale)
	dare, nameStart, nameEnd := t.DareNameless, 0, 0
	if card.Name != "" && covers(card.Name) {
		before, after, _ := strings.Cut(t.Dare("\x00"), "\x00")
		dare = before + card.Name + after
		nameStart, nameEnd = len(before), len(before)+len(card.Name)
	}
	dareFace, dareLines := fit(extraBold, dare, dareSize, columnWidth)
	targetFace, targetLines := fit(bold, t.Description(card.Score), targetSize, columnWidth)
	hostFace, _ := fit(bold, card.Host, hostSize, columnWidth)
	score := strconv.Itoa(card.Score)
	scoreFace, _ := fit(extraBold, score, scoreSize, scoreWidth)
	boxes := layout(lineCounts{Dare: len(dareLines), Target: len(targetLines)})

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	z := vector.NewRasterizer(0, 0)

	// The wordmark: the 40 px mark, a 12.5 px gap and the brand, as the story's 64 px and 20 px scaled.
	const markScale = float32(wordmarkSize) / 32
	markX, markY := float32(columnX), float32(centre(boxes.Wordmark))-wordmarkSize/2
	polygon(z, dst, foregroundMuted, markX, markY, markScale, [][2]float32{{5, 3}, {7, 3}, {7, 30}, {5, 30}})
	polygon(z, dst, accent, markX, markY, markScale, [][2]float32{{8, 4}, {27, 4}, {23, 10}, {27, 16}, {8, 16}})
	text(dst, face(extraBold, wordmarkSize), brand, fixed.Int26_6((columnX+wordmarkSize+12.5)*64), boxes.Wordmark, foregroundMuted)

	// The dare draws as runs of one colour, the name's bytes in accent.
	for i, line := range dareLines {
		end := line.start + len(line.text)
		cuts := []int{line.start, min(max(nameStart, line.start), end), min(max(nameEnd, line.start), end), end}
		x := fixed.I(columnX)
		for c := range 3 {
			from, to := cuts[c], cuts[c+1]
			if from == to {
				continue
			}
			ink := foreground
			if from >= nameStart && to <= nameEnd {
				ink = accent
			}
			x = text(dst, dareFace, dare[from:to], x, boxes.Dare[i], ink)
		}
	}
	for i, line := range targetLines {
		text(dst, targetFace, line.text, fixed.I(columnX), boxes.Target[i], foregroundMuted)
	}
	text(dst, hostFace, card.Host, fixed.I(columnX), boxes.Host, accent)

	for _, ring := range []struct {
		radius float32
		ink    color.RGBA
	}{{ruleRadius, rule}, {surfaceRadius, surface}, {discRadius, accent}} {
		disc(z, dst, ring.ink, medallionX, medallionY, ring.radius)
	}
	centred(dst, scoreFace, score, boxes.Score, accentInk)
	centred(dst, face(bold, inARowSize), t.InARow, boxes.InARow, accentInk)

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, fmt.Errorf("encode preview: %w", err)
	}
	return buf.Bytes(), nil
}

// line is one line of a broken text: its bytes and their offset in the whole text.
type line struct {
	text  string
	start int
}

func face(f *opentype.Font, size float64) font.Face {
	ff, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		// NewFace fails only on a non-positive size or DPI, which no caller passes.
		panic(fmt.Sprintf("preview: face at %v px: %v", size, err))
	}
	return ff
}

// fit breaks s into one line, or two at the space that makes the wider line narrowest, at size px, then
// shrinks the face until every line fits width.
func fit(f *opentype.Font, s string, size float64, width int) (font.Face, []line) {
	ff := face(f, size)
	lines := []line{{text: s}}
	limit := fixed.I(width)
	if font.MeasureString(ff, s) > limit {
		widest := fixed.Int26_6(1<<31 - 1)
		for i := strings.IndexByte(s, ' '); i != -1; i = nextSpace(s, i) {
			w := max(font.MeasureString(ff, s[:i]), font.MeasureString(ff, s[i+1:]))
			if w < widest {
				widest = w
				lines = []line{{text: s[:i]}, {text: s[i+1:], start: i + 1}}
			}
		}
	}
	for size > 1 && !fits(ff, lines, limit) {
		size--
		ff = face(f, size)
	}
	return ff, lines
}

func nextSpace(s string, i int) int {
	j := strings.IndexByte(s[i+1:], ' ')
	if j == -1 {
		return -1
	}
	return i + 1 + j
}

func fits(ff font.Face, lines []line, limit fixed.Int26_6) bool {
	for _, l := range lines {
		if font.MeasureString(ff, l.text) > limit {
			return false
		}
	}
	return true
}

func centre(b box) int { return b.Y + b.H/2 }

// text draws s from x with its ascent-to-descent box centred in b, as a canvas's middle baseline does,
// and returns the pen's x after it.
func text(dst draw.Image, ff font.Face, s string, x fixed.Int26_6, b box, ink color.RGBA) fixed.Int26_6 {
	m := ff.Metrics()
	d := font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(ink),
		Face: ff,
		Dot:  fixed.Point26_6{X: x, Y: fixed.I(centre(b)) + (m.Ascent-m.Descent)/2},
	}
	d.DrawString(s)
	return d.Dot.X
}

// centred draws s centred horizontally in b.
func centred(dst draw.Image, ff font.Face, s string, b box, ink color.RGBA) {
	text(dst, ff, s, fixed.I(b.X+b.W/2)-font.MeasureString(ff, s)/2, b, ink)
}

// polygon fills the closed polygon pts, given in a mark unit of scale px, with its origin at (x, y).
func polygon(z *vector.Rasterizer, dst *image.RGBA, ink color.RGBA, x, y, scale float32, pts [][2]float32) {
	minX, minY, maxX, maxY := pts[0][0], pts[0][1], pts[0][0], pts[0][1]
	for _, p := range pts[1:] {
		minX, minY, maxX, maxY = min(minX, p[0]), min(minY, p[1]), max(maxX, p[0]), max(maxY, p[1])
	}
	ox, oy := frame(z, x+minX*scale, y+minY*scale, x+maxX*scale, y+maxY*scale)
	z.MoveTo(x+pts[0][0]*scale-ox, y+pts[0][1]*scale-oy)
	for _, p := range pts[1:] {
		z.LineTo(x+p[0]*scale-ox, y+p[1]*scale-oy)
	}
	z.ClosePath()
	paint(z, dst, ink, ox, oy)
}

// disc fills a circle of radius r around (cx, cy) from four cubic Béziers.
func disc(z *vector.Rasterizer, dst *image.RGBA, ink color.RGBA, cx, cy, r float32) {
	const k = 0.5522847498 // control distance of a quarter circle, per unit radius
	c := k * r
	ox, oy := frame(z, cx-r, cy-r, cx+r, cy+r)
	cx, cy = cx-ox, cy-oy
	z.MoveTo(cx+r, cy)
	z.CubeTo(cx+r, cy+c, cx+c, cy+r, cx, cy+r)
	z.CubeTo(cx-c, cy+r, cx-r, cy+c, cx-r, cy)
	z.CubeTo(cx-r, cy-c, cx-c, cy-r, cx, cy-r)
	z.CubeTo(cx+c, cy-r, cx+r, cy-c, cx+r, cy)
	z.ClosePath()
	paint(z, dst, ink, ox, oy)
}

// frame sizes z to the whole pixels around the box from (x0, y0) to (x1, y1) and returns the box's integral
// origin, which the path's points subtract. Rasterizing only that box, not the canvas, keeps a render cheap.
func frame(z *vector.Rasterizer, x0, y0, x1, y1 float32) (ox, oy float32) {
	ox, oy = float32(math.Floor(float64(x0))), float32(math.Floor(float64(y0)))
	z.Reset(int(math.Ceil(float64(x1)))-int(ox), int(math.Ceil(float64(y1)))-int(oy))
	return ox, oy
}

// paint paints z's path in ink onto dst, with z's origin at (ox, oy).
func paint(z *vector.Rasterizer, dst *image.RGBA, ink color.RGBA, ox, oy float32) {
	size := z.Size()
	at := image.Pt(int(ox), int(oy))
	z.Draw(dst, image.Rectangle{Min: at, Max: at.Add(size)}, image.NewUniform(ink), image.Point{})
}
