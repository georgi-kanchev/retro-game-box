package main

import (
	"retro-game-box/box"
	"retro-game-box/box/input"

	"github.com/gdamore/tcell/v2"
)

var sound *box.Audio

func main() {
	box.Init(8, "spritesheet.png")

	sound = box.LoadSound("music.mp3")

	for box.KeepOpen() {
		if box.KeyIsJustPressedAndHeld(input.LowercaseA) {
			box.PlayMusic(sound)
		}

		box.SetTile(1, 1, box.Tile{ID: 60})
		box.SetTile(2, 1, box.Tile{ID: 61})
		box.SetTile(3, 1, box.Tile{ID: 62})
		box.SetTile(1, 2, box.Tile{ID: 85})
		box.SetTile(2, 2, box.Tile{ID: 86})
		box.SetTile(3, 2, box.Tile{ID: 87})

		var x, y = box.MousePosition()
		box.SetTile(x/8, y/4, box.Tile{ID: 19})

		box.DrawString(0, 0, tcell.StyleDefault, "hello, world!")
	}
}
