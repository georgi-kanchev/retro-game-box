package main

import (
	"retro-game-box/box"
	"retro-game-box/box/input"

	"github.com/gdamore/tcell/v2"
)

var sound *box.Audio

func main() {
	box.Init(8, "spritesheet.png")
	defer box.Close()

	for !box.WindowShouldClose() {
		box.BeginDrawing()
		box.HideCursor()

		// for y := range 9 {
		// 	for x := range 16 {
		// 		box.SetTile(x, y, box.Tile{ID: 3})
		// 	}
		// }

		if box.KeyIsJustPressedAndHeld(input.LowercaseA) {
			box.PlaySound(sound)
		}

		box.SetTile(1, 1, box.Tile{ID: 17})
		box.SetTile(0, 2, box.Tile{ID: 18})
		box.SetTile(1, 2, box.Tile{ID: 19})

		// var statsStyle = tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
		box.DrawString(0, 0, tcell.StyleDefault, "hello, world!")
		// box.DrawString(0, 1, statsStyle, box.WriteMemoryUsage())
		box.EndDrawing()
	}
}
