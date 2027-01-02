package main

import (
	"retro-game-box/box"
	"retro-game-box/box/input"

	"github.com/gdamore/tcell/v2"
)

var sound *box.Audio

func main() {
	box.Init(12, "urizen.png")

	sound = box.LoadSound("music.mp3")

	for box.KeepOpen() {
		if box.KeyIsJustPressedAndHeld(input.LowercaseA) {
			box.PlayMusic(sound)
		}

		for x := range 13 {
			for y := range 9 {
				box.SetTile(x, y, box.Tile{ID: 3536 + x ^ y})
			}
		}

		var x, y = box.MousePosition()
		box.SetTile(x/12, y/6, box.Tile{ID: 1})

		box.DrawString(0, 0, tcell.StyleDefault, "hello, world!")
	}
}
