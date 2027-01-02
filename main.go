package main

import (
	"retro-game-box/box"
	"retro-game-box/box/input"

	"github.com/gdamore/tcell/v2"
)

var sound *box.Audio

func main() {
	box.Init(12, "urizen.png")

	sound = box.LoadAudio("music.mp3")

	for box.KeepOpen() {
		if box.KeyIsJustPressedAndHeld(input.LowercaseA) {
			box.PlayMusic(sound)
		}

		for x := range 13 {
			for y := range 9 {
				box.SetTile(uint(x), uint(y), uint(3536+x^y))
			}
		}

		var x, y = box.MousePosition()
		box.SetTile(uint(x)/12, uint(y)/6, 1)

		box.DrawString(0, 0, tcell.StyleDefault, "hello, world!")
	}
}
