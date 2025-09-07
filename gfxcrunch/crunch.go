package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"os"
	"strings"

	_ "image/png"

	_ "image/gif"
)

var ErrImgNotDivisble = errors.New("image size not divisible by 8")

func crunch(inputPath, outputPath string) error {
	inputFile, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer inputFile.Close()

	if outputPath == "" {
		dotIndex := strings.LastIndex(inputPath, ".")
		if dotIndex >= 0 {
			outputPath = inputPath[:dotIndex] + ".bin"
		} else {
			outputPath = inputPath + ".bin"
		}
	}

	outputFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outputFile.Close()

	return crunchFiles(inputFile, outputFile)
}

func crunchFiles(r io.Reader, w io.Writer) error {
	img, _, err := image.Decode(r)
	if err != nil {
		return fmt.Errorf("can't decode image: %w", err)
	}
	vprintf("image bounds: %v", img.Bounds())

	if img.Bounds().Dx()%8 != 0 || img.Bounds().Dy()%8 != 0 {
		return ErrImgNotDivisble
	}

	xTileCount := img.Bounds().Dx() / 8
	yTileCount := img.Bounds().Dy() / 8
	tileCount := xTileCount * yTileCount
	vprintf("tile count: %d (%dx%d)", tileCount, xTileCount, yTileCount)

	for y := range yTileCount {
		for x := range xTileCount {
			tx := x * 8
			ty := y * 8

			err := crunchTile(img, tx, ty, w)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func crunchTile(img image.Image, tx, ty int, w io.Writer) error {
	tx = img.Bounds().Min.X + tx
	ty = img.Bounds().Min.Y + ty

	tileData := make([]byte, 16)
	loPlane := tileData[0:8]
	hiPlane := tileData[8:16]

	for row := range 8 {
		for col := range 8 {
			color := crunchPixel(img.At(tx+col, ty+row))

			loPlane[row] = loPlane[row]<<1 | byte(color&1)
			hiPlane[row] = hiPlane[row]<<1 | byte((color>>1)&1)
		}
	}

	_, err := w.Write(tileData)
	return err
}

func crunchPixel(c color.Color) int {
	r, g, b, _ := c.RGBA()
	rf := float32(r) / float32(0xFFFF)
	gf := float32(g) / float32(0xFFFF)
	bf := float32(b) / float32(0xFFFF)
	xx := (rf + gf + bf) / 3

	if xx < 0.25 {
		return 0
	} else if xx < 0.5 {
		return 1
	} else if xx < 0.75 {
		return 2
	} else {
		return 3
	}
}
