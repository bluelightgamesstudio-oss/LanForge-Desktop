package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	const size = 512
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	// Background gradient - cyan to purple
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			r := uint8(51 + (x * 90 / size))
			g := uint8(141 + (y * 50 / size))
			b := uint8(255)
			img.Set(x, y, color.RGBA{r, g, b, 255})
		}
	}

	// Draw a simple "L" shape in white
	white := color.RGBA{255, 255, 255, 255}
	thickness := size / 10
	
	// Vertical bar
	for y := size/5; y < 4*size/5; y++ {
		for x := size/5; x < size/5+thickness; x++ {
			img.Set(x, y, white)
		}
	}
	
	// Horizontal bar
	for x := size/5; x < 4*size/5; x++ {
		for y := 4*size/5 - thickness; y < 4*size/5; y++ {
			img.Set(x, y, white)
		}
	}

	// Small square at corner (representing "forge")
	squareSize := size / 8
	for y := 4*size/5 + size/20; y < 4*size/5 + size/20 + squareSize; y++ {
		for x := 4*size/5 - squareSize - size/20; x < 4*size/5 - size/20; x++ {
			img.Set(x, y, white)
		}
	}

	f, err := os.Create("assets/icon.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	png.Encode(f, img)
	println("Created assets/icon.png")
}