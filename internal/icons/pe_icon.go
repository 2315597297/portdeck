package icons

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
)

// Pure-Go Windows PE .rsrc icon extractor (RT_GROUP_ICON=14, RT_ICON=3) and ICO/DIB decoders.

const (
	rtIcon      = 3
	rtGroupIcon = 14
)

type peDirEntry struct {
	id       uint32
	isName   bool
	isSubdir bool
	offset   uint32
}

func extractBestPEIcon(exePath string) ([]byte, error) {
	f, err := pe.Open(exePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sec := f.Section(".rsrc")
	if sec == nil {
		return nil, fmt.Errorf("no .rsrc section")
	}
	rsrc, err := sec.Data()
	if err != nil || len(rsrc) < 16 {
		return nil, fmt.Errorf("read .rsrc failed: %v", err)
	}
	baseRVA := sec.VirtualAddress

	typeEntries := readPEResourceDir(rsrc, 0)
	iconMap := make(map[uint32][]byte) // RT_ICON id -> bytes
	var groupBlobs [][]byte

	for _, te := range typeEntries {
		if te.isName || !te.isSubdir {
			continue
		}
		if te.id == rtIcon {
			for _, nameEnt := range readPEResourceDir(rsrc, te.offset) {
				if !nameEnt.isSubdir {
					continue
				}
				for _, langEnt := range readPEResourceDir(rsrc, nameEnt.offset) {
					if langEnt.isSubdir {
						continue
					}
					if blob, ok := readPEDataBlob(rsrc, baseRVA, langEnt.offset); ok {
						iconMap[nameEnt.id] = blob
						break
					}
				}
			}
		} else if te.id == rtGroupIcon {
			for _, nameEnt := range readPEResourceDir(rsrc, te.offset) {
				if !nameEnt.isSubdir {
					continue
				}
				for _, langEnt := range readPEResourceDir(rsrc, nameEnt.offset) {
					if langEnt.isSubdir {
						continue
					}
					if blob, ok := readPEDataBlob(rsrc, baseRVA, langEnt.offset); ok {
						groupBlobs = append(groupBlobs, blob)
						break
					}
				}
			}
		}
	}

	if len(iconMap) == 0 {
		return nil, fmt.Errorf("no icons found")
	}

	// Pick the highest-resolution entry from the primary RT_GROUP_ICON.
	var bestBlob []byte
	bestScore := -1

	if len(groupBlobs) > 0 {
		g := groupBlobs[0]
		if len(g) >= 6 {
			count := int(binary.LittleEndian.Uint16(g[4:6]))
			for i := 0; i < count; i++ {
				off := 6 + i*14
				if off+14 > len(g) {
					break
				}
				w := int(g[off])
				if w == 0 {
					w = 256
				}
				h := int(g[off+1])
				if h == 0 {
					h = 256
				}
				bpp := int(binary.LittleEndian.Uint16(g[off+6 : off+8]))
				if bpp == 0 {
					bpp = 32
				}
				iconID := uint32(binary.LittleEndian.Uint16(g[off+12 : off+14]))
				blob, ok := iconMap[iconID]
				if !ok {
					continue
				}
				score := w*h*10 + bpp
				if bytes.HasPrefix(blob, []byte{0x89, 'P', 'N', 'G'}) {
					score += 500000
				}
				if score > bestScore {
					bestScore = score
					bestBlob = blob
				}
			}
		}
	}

	// Fallback: pick the largest icon blob directly if group parsing didn't match.
	if len(bestBlob) == 0 {
		for _, blob := range iconMap {
			score := len(blob)
			if bytes.HasPrefix(blob, []byte{0x89, 'P', 'N', 'G'}) {
				score += 500000
			}
			if score > bestScore {
				bestScore = score
				bestBlob = blob
			}
		}
	}

	if len(bestBlob) == 0 {
		return nil, fmt.Errorf("no usable icon image")
	}
	return bestBlob, nil
}

func readPEResourceDir(rsrc []byte, off uint32) []peDirEntry {
	if int(off)+16 > len(rsrc) {
		return nil
	}
	numNamed := int(binary.LittleEndian.Uint16(rsrc[off+12 : off+14]))
	numID := int(binary.LittleEndian.Uint16(rsrc[off+14 : off+16]))
	total := numNamed + numID
	if total <= 0 || total > 4096 {
		return nil
	}
	out := make([]peDirEntry, 0, total)
	cursor := int(off) + 16
	for i := 0; i < total; i++ {
		if cursor+8 > len(rsrc) {
			break
		}
		nameOrID := binary.LittleEndian.Uint32(rsrc[cursor : cursor+4])
		dataOrSub := binary.LittleEndian.Uint32(rsrc[cursor+4 : cursor+8])
		cursor += 8
		out = append(out, peDirEntry{
			id:       nameOrID & 0x7fffffff,
			isName:   (nameOrID & 0x80000000) != 0,
			isSubdir: (dataOrSub & 0x80000000) != 0,
			offset:   dataOrSub & 0x7fffffff,
		})
	}
	return out
}

func readPEDataBlob(rsrc []byte, baseRVA, entryOff uint32) ([]byte, bool) {
	if int(entryOff)+16 > len(rsrc) {
		return nil, false
	}
	rva := binary.LittleEndian.Uint32(rsrc[entryOff : entryOff+4])
	size := binary.LittleEndian.Uint32(rsrc[entryOff+4 : entryOff+8])
	if rva < baseRVA || size == 0 || size > 8*1024*1024 {
		return nil, false
	}
	rel := int(rva - baseRVA)
	if rel < 0 || rel+int(size) > len(rsrc) {
		return nil, false
	}
	return rsrc[rel : rel+int(size)], true
}

func extractBestFromICO(ico []byte) ([]byte, error) {
	if len(ico) < 6 {
		return nil, fmt.Errorf("short ico")
	}
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	if count <= 0 || count > 128 {
		return nil, fmt.Errorf("invalid ico count")
	}
	var best []byte
	bestScore := -1
	for i := 0; i < count; i++ {
		off := 6 + i*16
		if off+16 > len(ico) {
			break
		}
		w := int(ico[off])
		if w == 0 {
			w = 256
		}
		h := int(ico[off+1])
		if h == 0 {
			h = 256
		}
		bpp := int(binary.LittleEndian.Uint16(ico[off+6 : off+8]))
		if bpp == 0 {
			bpp = 32
		}
		size := int(binary.LittleEndian.Uint32(ico[off+8 : off+12]))
		imgOff := int(binary.LittleEndian.Uint32(ico[off+12 : off+16]))
		if imgOff < 0 || size <= 0 || imgOff+size > len(ico) {
			continue
		}
		blob := ico[imgOff : imgOff+size]
		score := w*h*10 + bpp
		if bytes.HasPrefix(blob, []byte{0x89, 'P', 'N', 'G'}) {
			score += 500000
		}
		if score > bestScore {
			bestScore = score
			best = blob
		}
	}
	if len(best) == 0 {
		return nil, fmt.Errorf("no valid ico entry")
	}
	return best, nil
}

// decodeIconDIB decodes a Windows ICO/PE BITMAPINFOHEADER DIB (32bpp BGRA, 24bpp BGR, 8bpp or 4bpp indexed).
func decodeIconDIB(dib []byte) (image.Image, error) {
	if len(dib) < 40 {
		return nil, fmt.Errorf("short dib")
	}
	headerSize := int(binary.LittleEndian.Uint32(dib[0:4]))
	if headerSize < 40 || headerSize > len(dib) {
		return nil, fmt.Errorf("invalid dib header")
	}
	w := int(int32(binary.LittleEndian.Uint32(dib[4:8])))
	hRaw := int(int32(binary.LittleEndian.Uint32(dib[8:12])))
	bpp := int(binary.LittleEndian.Uint16(dib[14:16]))
	compression := binary.LittleEndian.Uint32(dib[16:20])
	clrUsed := int(binary.LittleEndian.Uint32(dib[32:36]))

	if w <= 0 || w > 1024 || hRaw == 0 || compression != 0 {
		return nil, fmt.Errorf("unsupported dib geometry %dx%d bpp=%d", w, hRaw, bpp)
	}
	topDown := hRaw < 0
	if topDown {
		hRaw = -hRaw
	}
	// ICO DIB height is doubled to account for XOR color bitmap + 1bpp AND transparency mask.
	h := hRaw / 2
	if h <= 0 {
		h = hRaw
	}
	if h > 1024 {
		return nil, fmt.Errorf("dib height too large")
	}

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	pixelOff := headerSize

	// Palette for <= 8bpp.
	var palette []color.NRGBA
	if bpp <= 8 {
		nColors := clrUsed
		if nColors == 0 {
			nColors = 1 << uint(bpp)
		}
		if pixelOff+nColors*4 > len(dib) {
			return nil, fmt.Errorf("truncated palette")
		}
		palette = make([]color.NRGBA, nColors)
		for i := 0; i < nColors; i++ {
			o := pixelOff + i*4
			palette[i] = color.NRGBA{R: dib[o+2], G: dib[o+1], B: dib[o], A: 255}
		}
		pixelOff += nColors * 4
	}

	rowStride := ((w*bpp + 31) / 32) * 4
	xorSize := rowStride * h
	if pixelOff+xorSize > len(dib) {
		return nil, fmt.Errorf("truncated xor bitmap")
	}
	andOff := pixelOff + xorSize
	andStride := ((w + 31) / 32) * 4
	hasAndMask := andOff+andStride*h <= len(dib)

	andBit := func(x, row int) bool {
		if !hasAndMask {
			return false
		}
		b := dib[andOff+row*andStride+(x/8)]
		return (b & (0x80 >> uint(x%8))) != 0
	}

	hasNonZeroAlpha := false
	if bpp == 32 {
		for row := 0; row < h && !hasNonZeroAlpha; row++ {
			for x := 0; x < w; x++ {
				if dib[pixelOff+row*rowStride+x*4+3] != 0 {
					hasNonZeroAlpha = true
					break
				}
			}
		}
	}

	for row := 0; row < h; row++ {
		y := h - 1 - row
		if topDown {
			y = row
		}
		rowBase := pixelOff + row*rowStride
		for x := 0; x < w; x++ {
			var c color.NRGBA
			switch bpp {
			case 32:
				o := rowBase + x*4
				a := dib[o+3]
				if !hasNonZeroAlpha {
					if andBit(x, row) {
						a = 0
					} else {
						a = 255
					}
				}
				c = color.NRGBA{R: dib[o+2], G: dib[o+1], B: dib[o], A: a}
			case 24:
				o := rowBase + x*3
				a := uint8(255)
				if andBit(x, row) {
					a = 0
				}
				c = color.NRGBA{R: dib[o+2], G: dib[o+1], B: dib[o], A: a}
			case 8:
				idx := int(dib[rowBase+x])
				if idx < len(palette) {
					c = palette[idx]
				}
				if andBit(x, row) {
					c.A = 0
				}
			case 4:
				b := dib[rowBase+x/2]
				var idx int
				if x%2 == 0 {
					idx = int(b >> 4)
				} else {
					idx = int(b & 0x0f)
				}
				if idx < len(palette) {
					c = palette[idx]
				}
				if andBit(x, row) {
					c.A = 0
				}
			default:
				return nil, fmt.Errorf("unsupported dib bpp %d", bpp)
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img, nil
}
