package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type ogRenderer struct {
	template    *image.RGBA
	fontBold    *opentype.Font
	fontRegular *opentype.Font
	fontMono    *opentype.Font
	cache       sync.Map // slug -> ogCacheEntry
}

type ogCacheEntry struct {
	data []byte
	etag string
}

func newOGRenderer(tmplBytes, boldBytes, regBytes, monoBytes []byte) (*ogRenderer, error) {
	img, err := png.Decode(bytes.NewReader(tmplBytes))
	if err != nil {
		return nil, fmt.Errorf("decode og template: %w", err)
	}
	b := img.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)

	fb, err := opentype.Parse(boldBytes)
	if err != nil {
		return nil, fmt.Errorf("parse bold font: %w", err)
	}
	fr, err := opentype.Parse(regBytes)
	if err != nil {
		return nil, fmt.Errorf("parse regular font: %w", err)
	}
	fm, err := opentype.Parse(monoBytes)
	if err != nil {
		return nil, fmt.Errorf("parse mono font: %w", err)
	}

	return &ogRenderer{
		template:    rgba,
		fontBold:    fb,
		fontRegular: fr,
		fontMono:    fm,
	}, nil
}

func newFace(f *opentype.Font, size float64) (font.Face, error) {
	return opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

func (r *ogRenderer) Render(c Component) ([]byte, string, error) {
	if v, ok := r.cache.Load(c.Slug); ok {
		entry := v.(ogCacheEntry)
		return entry.data, entry.etag, nil
	}

	dst := image.NewRGBA(r.template.Bounds())
	copy(dst.Pix, r.template.Pix)

	const safeLeft = 64
	const safeMaxW = 748

	// 1. Electric-lime category pill (top of safe zone)
	catText := strings.ToUpper(c.Category)
	catFace, err := newFace(r.fontBold, 15)
	if err != nil {
		return nil, "", err
	}
	defer catFace.Close()

	catW := measureSpaced(catFace, catText, 1.4)
	pillH := 36
	pillPadX := 16
	pillW := int(math.Ceil(catW)) + pillPadX*2
	pillY := 186
	drawRoundedRect(dst, safeLeft, pillY, pillW, pillH, 18,
		color.NRGBA{R: 163, G: 230, B: 53, A: 34},
		color.NRGBA{R: 190, G: 242, B: 100, A: 120},
	)
	drawSpacedText(dst, catFace, catText, float64(safeLeft+pillPadX), float64(pillY+23), 1.4, color.NRGBA{R: 190, G: 242, B: 100, A: 255})

	// 2. Large crisp white title (auto-scales down so long CamelCase names never truncate)
	titleSize := 58.0
	var titleFace font.Face
	var titleLines []string
	for _, sz := range []float64{58, 52, 48, 44, 40, 36} {
		f, err := newFace(r.fontBold, sz)
		if err != nil {
			return nil, "", err
		}
		lines := wrapText(f, c.Name, safeMaxW, 2)
		truncated := false
		maxLine := 0
		for _, ln := range lines {
			if strings.HasSuffix(ln, "…") {
				truncated = true
			}
			w := font.MeasureString(f, ln).Ceil()
			if w > maxLine {
				maxLine = w
			}
		}
		if (!truncated && maxLine <= safeMaxW) || sz == 36 {
			titleSize = sz
			titleFace = f
			titleLines = lines
			break
		}
		f.Close()
	}
	defer titleFace.Close()

	titleStartY := 288
	titleLineH := int(math.Round(titleSize * 1.16))
	for i, ln := range titleLines {
		drawString(dst, titleFace, ln, safeLeft, titleStartY+i*titleLineH, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	}

	// 3. Clean zinc description (2-3 lines wrapped cleanly)
	descFace, err := newFace(r.fontRegular, 24)
	if err != nil {
		return nil, "", err
	}
	defer descFace.Close()

	descLines := wrapText(descFace, c.Description, safeMaxW-10, 3)
	descStartY := titleStartY + (len(titleLines)-1)*titleLineH + 54
	const descLineH = 35
	for i, ln := range descLines {
		drawString(dst, descFace, ln, safeLeft, descStartY+i*descLineH, color.NRGBA{R: 161, G: 161, B: 170, A: 255})
	}

	// 4. Bottom-left subtle monospace shadcn CLI install pill
	promptPrefix := "$ "
	cmdText := fmt.Sprintf("npx shadcn@latest add https://barecn.kitze.io/r/%s.json", c.Slug)
	var monoFace font.Face
	const cmdMaxInnerW = 736
	for _, sz := range []float64{16.0, 15.0, 14.0, 13.0, 12.0} {
		f, err := newFace(r.fontMono, sz)
		if err != nil {
			return nil, "", err
		}
		totalW := font.MeasureString(f, promptPrefix+cmdText).Ceil()
		if totalW <= cmdMaxInnerW || sz == 12.0 {
			monoFace = f
			break
		}
		f.Close()
	}
	defer monoFace.Close()

	prefixW := font.MeasureString(monoFace, promptPrefix).Ceil()
	cmdW := font.MeasureString(monoFace, cmdText).Ceil()
	cmdPadX := 18
	cmdPillW := prefixW + cmdW + cmdPadX*2
	cmdPillH := 48
	cmdPillY := 518
	drawRoundedRect(dst, safeLeft, cmdPillY, cmdPillW, cmdPillH, 12,
		color.NRGBA{R: 20, G: 20, B: 24, A: 235},
		color.NRGBA{R: 63, G: 63, B: 70, A: 210},
	)
	cmdBaselineY := cmdPillY + 30
	drawString(dst, monoFace, promptPrefix, safeLeft+cmdPadX, cmdBaselineY, color.NRGBA{R: 190, G: 242, B: 100, A: 255})
	drawString(dst, monoFace, cmdText, safeLeft+cmdPadX+prefixW, cmdBaselineY, color.NRGBA{R: 228, G: 228, B: 231, A: 255})

	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, dst); err != nil {
		return nil, "", err
	}
	out := buf.Bytes()
	sum := sha256.Sum256(out)
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	r.cache.Store(c.Slug, ogCacheEntry{data: out, etag: etag})
	return out, etag, nil
}

func drawString(dst *image.RGBA, face font.Face, text string, x, y int, col color.Color) {
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
}

func measureSpaced(face font.Face, s string, tracking float64) float64 {
	var total float64
	runes := []rune(s)
	for i, r := range runes {
		adv, ok := face.GlyphAdvance(r)
		if ok {
			total += float64(adv) / 64.0
		}
		if i < len(runes)-1 {
			total += tracking
		}
	}
	return total
}

func drawSpacedText(dst *image.RGBA, face font.Face, s string, x, y, tracking float64, col color.Color) {
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(col),
		Face: face,
	}
	curX := x
	for _, r := range s {
		d.Dot = fixed.Point26_6{
			X: fixed.Int26_6(math.Round(curX * 64)),
			Y: fixed.Int26_6(math.Round(y * 64)),
		}
		d.DrawString(string(r))
		if adv, ok := face.GlyphAdvance(r); ok {
			curX += float64(adv)/64.0 + tracking
		}
	}
}

func wrapText(face font.Face, text string, maxWidth int, maxLines int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		cand := cur + " " + w
		if font.MeasureString(face, cand).Ceil() <= maxWidth {
			cur = cand
		} else {
			lines = append(lines, cur)
			cur = w
			if len(lines) == maxLines-1 {
				// Collect remainder on the last line and truncate gracefully if needed
				break
			}
		}
	}
	// If we broke early due to maxLines-1, append any remaining words onto cur
	consumed := 0
	for _, ln := range lines {
		consumed += len(strings.Fields(ln))
	}
	if consumed < len(words) {
		rem := strings.Join(words[consumed:], " ")
		if font.MeasureString(face, rem).Ceil() > maxWidth {
			rem = truncateWithEllipsis(face, rem, maxWidth)
		}
		lines = append(lines, rem)
	}
	return lines
}

func truncateWithEllipsis(face font.Face, s string, maxWidth int) string {
	ellipsis := "…"
	runes := []rune(s)
	for len(runes) > 1 {
		cand := strings.TrimSpace(string(runes)) + ellipsis
		if font.MeasureString(face, cand).Ceil() <= maxWidth {
			return cand
		}
		runes = runes[:len(runes)-1]
	}
	return ellipsis
}

// drawRoundedRect draws an anti-aliased filled + 1px bordered rounded rectangle using SDF coverage.
func drawRoundedRect(dst *image.RGBA, x, y, w, h int, radius float64, fill, border color.NRGBA) {
	halfW := float64(w) / 2.0
	halfH := float64(h) / 2.0
	cx := float64(x) + halfW
	cy := float64(y) + halfH
	r := math.Min(radius, math.Min(halfW, halfH))

	for py := y - 1; py <= y+h+1; py++ {
		if py < 0 || py >= dst.Bounds().Dy() {
			continue
		}
		for px := x - 1; px <= x+w+1; px++ {
			if px < 0 || px >= dst.Bounds().Dx() {
				continue
			}
			// Signed distance to rounded box
			dx := math.Abs(float64(px)+0.5-cx) - (halfW - r)
			dy := math.Abs(float64(py)+0.5-cy) - (halfH - r)
			ox := math.Max(dx, 0)
			oy := math.Max(dy, 0)
			dist := math.Hypot(ox, oy) + math.Min(math.Max(dx, dy), 0) - r

			// Fill alpha inside dist <= 0
			fillCov := clamp01(0.5 - dist)
			if fillCov <= 0 {
				continue
			}
			blendPixel(dst, px, py, fill, fillCov)

			// 1px stroke ring between -1.25 and 0
			if border.A > 0 {
				innerCov := clamp01(0.5 - (dist + 1.25))
				ringCov := clamp01(fillCov - innerCov)
				if ringCov > 0 {
					blendPixel(dst, px, py, border, ringCov)
				}
			}
		}
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func blendPixel(dst *image.RGBA, x, y int, src color.NRGBA, cov float64) {
	a := (float64(src.A) / 255.0) * cov
	if a <= 0 {
		return
	}
	off := dst.PixOffset(x, y)
	dr := float64(dst.Pix[off+0])
	dg := float64(dst.Pix[off+1])
	db := float64(dst.Pix[off+2])
	inv := 1.0 - a
	dst.Pix[off+0] = uint8(math.Round(float64(src.R)*a + dr*inv))
	dst.Pix[off+1] = uint8(math.Round(float64(src.G)*a + dg*inv))
	dst.Pix[off+2] = uint8(math.Round(float64(src.B)*a + db*inv))
	dst.Pix[off+3] = 255
}
