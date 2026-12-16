package icons

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"strings"
)

func extractSVGAccentColor(data []byte) string {
	s := string(data)
	for i := 0; i < len(s)-6; i++ {
		if s[i] != '#' {
			continue
		}
		hexStr := s[i+1 : i+7]
		valid := true
		for j := 0; j < 6; j++ {
			c := hexStr[j]
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		low := strings.ToLower(hexStr)
		// Skip near-black, near-white, and neutral grays to prefer the brand accent.
		if low == "000000" || low == "ffffff" || low == "111111" || low == "09090b" || low == "18181b" || low == "f4f4f5" {
			continue
		}
		r, g, b := parseHexByte(low[0:2]), parseHexByte(low[2:4]), parseHexByte(low[4:6])
		maxC := maxInt(r, maxInt(g, b))
		minC := minInt(r, minInt(g, b))
		if maxC-minC >= 36 && maxC >= 70 {
			return "#" + low
		}
	}
	return ""
}

func accentFromImageBytes(raw []byte) string {
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return ""
	}
	return DominantColorHex(img)
}

// DominantColorHex extracts the most representative vibrant brand color from an icon image.
func DominantColorHex(img image.Image) string {
	if img == nil {
		return ""
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return ""
	}
	stepX := maxInt(1, w/48)
	stepY := maxInt(1, h/48)

	type bucket struct {
		weight  float64
		r, g, b float64
	}
	var buckets [24]bucket

	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			if a16 < 0x8000 {
				continue
			}
			rf := float64(r16>>8) / 255.0
			gf := float64(g16>>8) / 255.0
			bf := float64(b16>>8) / 255.0

			mx := math.Max(rf, math.Max(gf, bf))
			mn := math.Min(rf, math.Min(gf, bf))
			delta := mx - mn
			if delta < 0.14 || mx < 0.18 || mn > 0.88 {
				continue // skip near-gray, black, and white pixels
			}
			sat := delta / mx
			var hue float64
			switch mx {
			case rf:
				hue = math.Mod((gf-bf)/delta, 6)
			case gf:
				hue = (bf-rf)/delta + 2
			default:
				hue = (rf-gf)/delta + 4
			}
			hue *= 60
			if hue < 0 {
				hue += 360
			}
			idx := int(hue/15.0) % 24
			// Weight strongly toward vivid, mid-bright brand colors.
			weight := sat * sat * (0.4 + 0.6*mx)
			buckets[idx].weight += weight
			buckets[idx].r += rf * weight
			buckets[idx].g += gf * weight
			buckets[idx].b += bf * weight
		}
	}

	bestIdx := -1
	bestW := 0.0
	for i := range buckets {
		if buckets[i].weight > bestW {
			bestW = buckets[i].weight
			bestIdx = i
		}
	}
	if bestIdx < 0 || bestW < 0.05 {
		return ""
	}
	r := uint8(math.Round((buckets[bestIdx].r / bestW) * 255))
	g := uint8(math.Round((buckets[bestIdx].g / bestW) * 255))
	bl := uint8(math.Round((buckets[bestIdx].b / bestW) * 255))
	return fmt.Sprintf("#%02x%02x%02x", r, g, bl)
}

func parseHexByte(h string) int {
	val := 0
	for i := 0; i < 2; i++ {
		val <<= 4
		c := h[i]
		switch {
		case c >= '0' && c <= '9':
			val |= int(c - '0')
		case c >= 'a' && c <= 'f':
			val |= int(c-'a') + 10
		}
	}
	return val
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
