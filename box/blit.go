package box

import "github.com/gdamore/tcell/v2"

const (
	upper = '▀' // fg = top    | bg = bottom
	lower = '▄' // fg = bottom | bg = top
	full  = '█'
)

func BlitHalfBlocks(pixels []tcell.Color, width, height, offX, offY int, bg tcell.Color) {
	if width <= 0 || height <= 0 || len(pixels) < width*height {
		return
	}

	tw, th := screen.Size()

	for cy := range (height + 1) / 2 {
		sy := offY + cy
		if sy < 0 {
			continue
		}
		if sy >= th {
			break
		}

		py := cy * 2
		topRow := pixels[py*width : (py+1)*width]
		var botRow []tcell.Color
		if py+1 < height {
			botRow = pixels[(py+1)*width : (py+2)*width]
		}

		for cx := range width {
			sx := offX + cx
			if sx < 0 {
				continue
			}
			if sx >= tw {
				break
			}

			top := topRow[cx]
			bot := tcell.ColorDefault
			if botRow != nil {
				bot = botRow[cx]
			}
			if top == tcell.ColorDefault && bot == tcell.ColorDefault {
				continue
			}

			prev := readScreenHalves(sx, sy)
			ch, fg, cellBg := mergeHalfBlock(top, bot, bg, prev)

			screen.SetContent(sx, sy, ch, nil, tcell.StyleDefault.Foreground(fg).Background(cellBg))
		}
	}
}

type cellHalves struct {
	top tcell.Color
	bot tcell.Color
	ok  bool
}

func readScreenHalves(x, y int) cellHalves {
	text, style, _ := screen.Get(x, y)
	fg, bg, _ := style.Decompose()

	var ch rune
	for _, r := range text {
		ch = r
		break
	}

	switch ch {
	case upper:
		return cellHalves{top: fg, bot: bg, ok: true}
	case lower:
		return cellHalves{top: bg, bot: fg, ok: true}
	case full:
		return cellHalves{top: fg, bot: fg, ok: true}
	case 0, ' ':
		return cellHalves{top: tcell.ColorDefault, bot: tcell.ColorDefault, ok: true}
	default:
		return cellHalves{ok: false}
	}
}

func resolveHalf(cur, prev, fallback tcell.Color, hasPrev bool) tcell.Color {
	if cur != tcell.ColorDefault {
		return cur
	}
	if hasPrev && prev != tcell.ColorDefault {
		return prev
	}
	return fallback
}

func mergeHalfBlock(top, bot, fallbackBg tcell.Color, prev cellHalves) (rune, tcell.Color, tcell.Color) {
	switch {
	case top != tcell.ColorDefault && bot == tcell.ColorDefault:
		mergedBot := resolveHalf(bot, prev.bot, fallbackBg, prev.ok)
		return upper, top, mergedBot

	case top == tcell.ColorDefault && bot != tcell.ColorDefault:
		mergedTop := resolveHalf(top, prev.top, fallbackBg, prev.ok)
		return lower, bot, mergedTop

	default:
		return upper, top, bot
	}
}
