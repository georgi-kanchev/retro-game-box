package box

import "github.com/gdamore/tcell/v2"

func Init(tileSize int, atlasPath string) {
	screen, _ = tcell.NewScreen()
	screen.Init()
	screen.EnableMouse()

	engineTileSize = tileSize
	engineAtlas, engineAtlasW, _ = LoadPNG(atlasPath)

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
