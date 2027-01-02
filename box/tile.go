package box

import "github.com/gdamore/tcell/v2"

// Tile identifies a sprite in the atlas.
// ID is the 1D index of the tile in the atlas (row-major, zero-based).
type Tile struct {
	ID int
}

var engineAtlas []tcell.Color
var atlasColumns int

var engineTileSize int

// tilePixels is a reusable scratch buffer for one tile's pixel data.
// It grows as needed to fit the current tile size.
var tilePixels []tcell.Color

// tileGrid is a flat row-major backing store for the tile grid.
// tileGridW is its width in tiles; height is len(tileGrid)/tileGridW.
var tileGrid []Tile
var tileGridW int

// cellsPerTile returns the terminal cells a tile occupies on each axis.
// Halfblocks pack 1×2 vertical pixels into each cell.
func cellsPerTile() (tcw, tch int) {
	return engineTileSize, (engineTileSize + 1) / 2
}

// InitTileGrid sizes the tile grid to match the current terminal dimensions.
// Call on startup and after every resize.
func InitTileGrid() {
	tw, th := screen.Size()
	tcw, tch := cellsPerTile()
	if tcw <= 0 || tch <= 0 {
		return
	}
	w, h := tw/tcw, th/tch
	need := w * h
	if need > cap(tileGrid) {
		tileGrid = make([]Tile, need)
	} else {
		tileGrid = tileGrid[:need]
		clear(tileGrid)
	}
	tileGridW = w
}

// SetTile blits tile t from the atlas at tile grid position (col, row)
// preserving each pixel's own color from engineAtlas.
func SetTile(col, row int, t Tile) {
	tcw, tch := cellsPerTile()
	if engineTileSize <= 0 || tcw <= 0 || tch <= 0 || atlasColumns <= 0 || t.ID < 0 {
		return
	}
	if tileGridW > 0 && (col < 0 || row < 0 || col >= tileGridW) {
		return
	}

	tilesPerRow := atlasColumns / engineTileSize
	if tilesPerRow <= 0 {
		return
	}
	srcX := (t.ID % tilesPerRow) * engineTileSize
	srcY := (t.ID / tilesPerRow) * engineTileSize
	if srcX+engineTileSize > atlasColumns {
		return
	}

	atlasRows := len(engineAtlas) / atlasColumns
	if srcY+engineTileSize > atlasRows {
		return
	}

	need := engineTileSize * engineTileSize
	if cap(tilePixels) < need {
		tilePixels = make([]tcell.Color, need)
	} else {
		tilePixels = tilePixels[:need]
	}

	for y := range engineTileSize {
		dstRow := y * engineTileSize
		srcStart := (srcY+y)*atlasColumns + srcX
		copy(tilePixels[dstRow:dstRow+engineTileSize], engineAtlas[srcStart:srcStart+engineTileSize])
	}

	BlitHalfBlocks(tilePixels, engineTileSize, engineTileSize, col*tcw, row*tch, tcell.ColorDefault)

	idx := row*tileGridW + col
	if idx >= 0 && idx < len(tileGrid) {
		tileGrid[idx] = t
	}
}

// GetTile returns the tile at (col, row) from the backing grid.
func GetTile(col, row int) Tile {
	idx := row*tileGridW + col
	if idx >= 0 && idx < len(tileGrid) {
		return tileGrid[idx]
	}
	return Tile{}
}

// ClearTile erases the tile at (col, row).
func ClearTile(col, row int) {
	tcw, tch := cellsPerTile()
	for cy := range tch {
		for cx := range tcw {
			screen.SetContent(col*tcw+cx, row*tch+cy, ' ', nil, tcell.StyleDefault)
		}
	}
	idx := row*tileGridW + col
	if idx >= 0 && idx < len(tileGrid) {
		tileGrid[idx] = Tile{}
	}
}
