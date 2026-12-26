package box

import "github.com/gdamore/tcell/v2"

const (
	upperHalfBlock = '\u2580' // ▀: fg = top, bg = bottom
	lowerHalfBlock = '\u2584' // ▄: fg = bottom, bg = top
)

// BlitHalfBlocks renders a flat row-major pixel array to the tcell backbuffer.
// Each 1×2 vertical pair of pixels maps to one terminal cell using foreground
// for the top pixel and background for the bottom pixel.
func BlitHalfBlocks(pixels []tcell.Color, width, height, offX, offY int, bg tcell.Color) {
	if width <= 0 || height <= 0 || len(pixels) < width*height {
		return
	}

	tw, th := screen.Size()
	cellRows := (height + 1) / 2

	for cy := range cellRows {
		sy := offY + cy
		if sy < 0 {
			continue
		}
		if sy >= th {
			break
		}

		py := cy * 2
		rowOff := py * width
		botOff := (py + 1) * width

		for cx := range width {
			sx := offX + cx
			if sx < 0 {
				continue
			}
			if sx >= tw {
				break
			}

			top := pixels[rowOff+cx]
			bot := tcell.ColorDefault
			if py+1 < height {
				bot = pixels[botOff+cx]
			}

			ch, fg, cellBg := resolveHalfBlock(top, bot, bg)
			style := tcell.StyleDefault.Foreground(fg).Background(cellBg)
			screen.SetContent(sx, sy, ch, nil, style)
		}
	}
}

func resolveHalfBlock(top, bot, fallbackBg tcell.Color) (rune, tcell.Color, tcell.Color) {
	switch {
	case top == tcell.ColorDefault && bot == tcell.ColorDefault:
		return ' ', tcell.ColorDefault, fallbackBg
	case top != tcell.ColorDefault && bot == tcell.ColorDefault:
		return upperHalfBlock, top, fallbackBg
	case top == tcell.ColorDefault && bot != tcell.ColorDefault:
		return lowerHalfBlock, bot, fallbackBg
	default:
		return upperHalfBlock, top, bot
	}
}
