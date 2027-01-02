package box

import (
	"image/png"
	"os"

	"github.com/gdamore/tcell/v2"
)

func Init(tileSize int, atlasPath string) {
	screen, _ = tcell.NewScreen()
	screen.Init()
	screen.EnableMouse()

	engineTileSize = tileSize
	engineAtlas, atlasColumns, _ = loadPNG(atlasPath)

	InitTileGrid()

	events = make(chan tcell.Event, 64)
	go func() {
		for {
			ev := screen.PollEvent()
			if ev == nil {
				return
			}
			events <- ev
		}
	}()
}

func KeepOpen() bool {
	screen.Show()
	clearInput()

exit:
	for {
		select {
		case ev := <-events:
			if _, ok := ev.(*tcell.EventResize); ok {
				InitTileGrid()
			}
			processEvent(ev)
		default:
			screen.Clear()
			break exit
		}
	}
	return true
}
func Quit() {
	screen.Fini()
	screen = nil
}

func DrawString(x, y int, style tcell.Style, msg string) {
	var startX = x
	for _, r := range msg {
		if r == '\n' {
			y++
			x = startX
			continue
		}
		screen.SetContent(x, y, r, nil, style)
		x++
	}
}

// private ========================================================

var screen tcell.Screen
var events chan tcell.Event

// loadPNG decodes a PNG file and returns a flat row-major pixel array
// alongside its width and height. Pixels with alpha below 50% map to
// ColorDefault; opaque pixels preserve their RGB colors.
func loadPNG(path string) (pixels []tcell.Color, width, height int) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, 0
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		return nil, 0, 0
	}

	b := img.Bounds()
	w := b.Dx()
	h := b.Dy()
	if w <= 0 || h <= 0 {
		return nil, 0, 0
	}

	pixels = make([]tcell.Color, w*h)
	for y := range h {
		row := y * w
		for x := range w {
			r16, g16, b16, a16 := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			if a16 < 0x8000 {
				pixels[row+x] = tcell.ColorDefault
				continue
			}

			// Un-premultiply if needed, then scale 16-bit -> 8-bit.
			if a16 < 0xffff {
				r16 = (r16 * 0xffff) / a16
				g16 = (g16 * 0xffff) / a16
				b16 = (b16 * 0xffff) / a16
			}
			r8 := uint8(r16 >> 8)
			g8 := uint8(g16 >> 8)
			b8 := uint8(b16 >> 8)

			pixels[row+x] = tcell.NewRGBColor(int32(r8), int32(g8), int32(b8))
		}
	}
	return pixels, w, h
}
