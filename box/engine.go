package box

import (
	"github.com/gdamore/tcell/v2"
)

var (
	screen     tcell.Screen
	shouldQuit bool
	events     chan tcell.Event
)

func Init(tileSize int, atlasPath string) {
	s, err := tcell.NewScreen()
	if err != nil {
		return
	}
	if err := s.Init(); err != nil {
		return
	}
	s.EnableMouse()
	screen = s
	shouldQuit = false

	engineTileSize = tileSize
	engineAtlas, engineAtlasW, _ = LoadPNG(atlasPath)
	InitTileGrid()

	events = make(chan tcell.Event, 64)
	go func() {
		for {
			ev := s.PollEvent()
			if ev == nil {
				return
			}
			events <- ev
		}
	}()
}

func Close() {
	shouldQuit = true
	if screen != nil {
		screen.Fini()
		screen = nil
	}
}

func WindowShouldClose() bool {
	return shouldQuit
}
func Quit() {
	shouldQuit = true
}
func HideCursor() {
	if screen != nil {
		screen.HideCursor()
	}
}
func ShowCursor(x, y int) {
	if screen != nil {
		screen.ShowCursor(x, y)
	}
}

func BeginDrawing() {
	clearInput()
	for {
		select {
		case ev := <-events:
			if _, ok := ev.(*tcell.EventResize); ok {
				InitTileGrid()
			}
			processEvent(ev)
		default:
			screen.Clear()
			return
		}
	}
}

func EndDrawing() {
	if screen != nil {
		screen.Show()
	}
}

func DrawString(x, y int, style tcell.Style, msg string) {
	if screen == nil {
		return
	}
	startX := x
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
