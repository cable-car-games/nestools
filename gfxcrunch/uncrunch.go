package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
)

var ErrBinNotDivisible = errors.New("tile data size not divisible by 16")

func uncrunch(inputPath, outputPath string) error {
	inputFile, err := openInputFile(inputPath)
	if err != nil {
		return err
	}
	defer inputFile.Close()

	outputFile, err := openOutputFile(outputPath, inputPath, ".png")
	if err != nil {
		return err
	}
	defer outputFile.Close()

	return uncrunchFiles(inputFile, outputFile)
}

func uncrunchFiles(r io.ReadSeeker, w io.Writer) error {
	dataSize, err := getReadSeekerSize(r)
	if err != nil {
		return fmt.Errorf("can't get data size: %w", err)
	}
	vprintf("tile data size: %d", dataSize)

	if dataSize%16 != 0 {
		return ErrBinNotDivisible
	}

	tileCount := dataSize / 16

	yTileCount := tileCount / 16
	if tileCount%16 > 0 {
		yTileCount++
	}
	vprintf("tile count: %d (%dx%d)", tileCount, 16, yTileCount)

	img := image.NewPaletted(image.Rect(0, 0, 16*8, int(yTileCount*8)), uncrunchPalette())
	for tileIndex := range tileCount {
		vprintf("tile %d", tileIndex)
		tx := int(tileIndex%16) * 8
		ty := int(tileIndex/16) * 8

		err := uncrunchTile(r, img, tx, ty)
		if err != nil {
			return err
		}
	}

	err = png.Encode(w, img)
	if err != nil {
		return err
	}

	return nil
}

func uncrunchTile(r io.Reader, img *image.Paletted, tx, ty int) error {
	tileData := make([]byte, 16)
	loPlane := tileData[0:8]
	hiPlane := tileData[8:16]

	nRead, err := r.Read(tileData)
	if err != nil {
		return err
	}
	if nRead < len(tileData) {
		panic("oops")
	}

	for row := range 8 {
		for col := range 8 {
			color := loPlane[row]>>(7-col)&1 | (hiPlane[row]>>(7-col)&1)<<1
			vprintf("  color %d", color)
			img.SetColorIndex(tx+col, ty+row, color)
		}
	}

	return nil
}

func getReadSeekerSize(r io.ReadSeeker) (int64, error) {
	currentPosition, err := r.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0, err
	}

	endPosition, err := r.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, err
	}

	_, err = r.Seek(currentPosition, io.SeekStart)
	if err != nil {
		return 0, err
	}

	return endPosition - currentPosition, nil
}

func uncrunchPalette() color.Palette {
	return color.Palette{
		color.Gray{0},
		color.Gray{85},
		color.Gray{170},
		color.Gray{255},
	}
}
