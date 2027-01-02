package box

import "github.com/gdamore/tcell/v2"

func BlitHalfBlocks(pixels []tcell.Color, width, height, offX, offY int, bg tcell.Color) {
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
