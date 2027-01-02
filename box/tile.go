package box

import "github.com/gdamore/tcell/v2"

func SetTile(col, row, tile uint) {
	tileSize := uint(atlasTileSize)
	tilesPerRow, atlasRows := atlasColumns/tileSize, uint(len(atlas))/atlasColumns
	srcX, srcY := (tile%tilesPerRow)*tileSize, (tile/tilesPerRow)*tileSize
	if srcX+tileSize > atlasColumns || srcY+tileSize > atlasRows {
		return
	}

	need := tileSize * tileSize
	if cap(tilePixels) < int(need) {
		tilePixels = make([]tcell.Color, need)
	} else {
		tilePixels = tilePixels[:need]
	}

	for y := range tileSize {
		dstRow := y * tileSize
		srcStart := (srcY+y)*atlasColumns + srcX
		copy(tilePixels[dstRow:dstRow+tileSize], atlas[srcStart:srcStart+tileSize])
	}

	tcw, tch := tileSize, (tileSize+1)/2
	drawTile(tilePixels, int(tileSize), int(tileSize), int(col*tcw), int(row*tch), tcell.ColorDefault)

	if tileGrid == nil {
		tileGrid = make(map[uint64]uint)
	}
	tileGrid[tileKey(col, row)] = tile
}

func GetTile(col, row uint) uint { return tileGrid[tileKey(col, row)] }
func ClearTiles()                { clear(tileGrid) }

// private ========================================================

var atlas []tcell.Color
var atlasColumns uint
var atlasTileSize byte
var tilePixels []tcell.Color // cached slice to avoid allocations in SetTile()
var tileGrid map[uint64]uint

func tileKey(col, row uint) uint64 { return uint64(uint32(col))<<32 | uint64(uint32(row)) }

func drawTile(pixels []tcell.Color, width, height, offX, offY int, bg tcell.Color) {
	if width <= 0 || height <= 0 || len(pixels) < width*height {
		return
	}

	const upper, lower, full = '▀', '▄', '█'
	tw, th := screen.Size()
	cxStart, cxEnd := max(0, -offX), min(width, tw-offX)
	cyStart, cyEnd := max(0, -offY), min((height+1)/2, th-offY)

	for cy := cyStart; cy < cyEnd; cy++ {
		sy := offY + cy
		topRow := pixels[cy*2*width : (cy*2+1)*width]
		var botRow []tcell.Color
		if cy*2+1 < height {
			botRow = pixels[(cy*2+1)*width : (cy*2+2)*width]
		}

		for cx := cxStart; cx < cxEnd; cx++ {
			top, bot := topRow[cx], tcell.ColorDefault
			if botRow != nil {
				bot = botRow[cx]
			}
			if top == tcell.ColorDefault && bot == tcell.ColorDefault {
				continue
			}

			sx := offX + cx
			if top != tcell.ColorDefault && bot != tcell.ColorDefault {
				screen.SetContent(sx, sy, upper, nil, tcell.StyleDefault.Foreground(top).Background(bot))
				continue
			}

			prevTop, prevBot := tcell.ColorDefault, tcell.ColorDefault
			text, style, _ := screen.Get(sx, sy)
			prevFg, prevBg, _ := style.Decompose()
			for _, r := range text {
				switch r {
				case upper:
					prevTop, prevBot = prevFg, prevBg
				case lower:
					prevTop, prevBot = prevBg, prevFg
				case full:
					prevTop, prevBot = prevFg, prevFg
				}
				break
			}

			ch, fg, fallback := lower, bot, prevTop
			if top != tcell.ColorDefault {
				ch, fg, fallback = upper, top, prevBot
			}
			cellBg := bg
			if fallback != tcell.ColorDefault {
				cellBg = fallback
			}

			screen.SetContent(sx, sy, ch, nil, tcell.StyleDefault.Foreground(fg).Background(cellBg))
		}
	}
}
