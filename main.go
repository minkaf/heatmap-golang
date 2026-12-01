package main

import (
	"fmt"
	"log"
	"math/rand"
)

type Number interface {
	/* Could add more number type, too lazy */
	~int | ~float32
}

func linearNorm[T Number](min, max, value T) float32 {
	if max == min {
		return 0
	}
	return float32(value-min) / float32(max-min)
}

func randomRange[T Number](min, max T) float32 {
	return rand.Float32()*float32((max-min)) + float32(min)
}

func generateData(row, col int, min, max float32) [][]float32 {
	var data [][]float32
	for range row {
		var rowData []float32
		for range col {
			rand := randomRange(min, max)
			rowData = append(rowData, rand)
		}
		data = append(data, rowData)
	}
	return data
}

func minmax[T Number](iterable []T) (T, T) {
	if len(iterable) < 1 {
		log.Fatal("argument for max() cannot be empty")
	}
	max := iterable[0]
	min := iterable[0]
	for _, n := range iterable[1:] {
		if n > max {
			max = n
		}
		if n < min {
			min = n
		}
	}
	return min, max
}

func getMinMaxData(data [][]float32) (float32, float32) {
	var flat []float32
	for row := range data {
		for _, col := range data[row] {
			flat = append(flat, col)
		}
	}
	return minmax(flat)
}

func main() {
	var dataMax float32 = 1000
	var dataMin float32 = 200
	dataRow := 30
	dataCol := 90
	data := generateData(dataRow, dataCol, dataMin, dataMax)
	min, max := getMinMaxData(data)
	var norms [][]float32
	for i := range data {
		var norm []float32
		for _, col := range data[i] {
			norm = append(norm, linearNorm(min, max, col))
		}
		norms = append(norms, norm)
	}

	rRandom := int(randomRange(0, 255))
	gRandom := int(randomRange(0, 255))
	bRandom := int(randomRange(0, 255))
	for i := 0; i < len(norms)-2; i += 2 {
		row1 := norms[i]
		row2 := norms[i+1]
		for j := range row1 {
			saturationFg := row1[j]
			saturationBg := row2[j]
			baseColor := newColor(rRandom, gRandom, bRandom)
			fg := baseColor.normalize(saturationFg)
			bg := baseColor.normalize(saturationBg)
			block := getHalfBlock(fg, bg)
			fmt.Print(block)
		}
		fmt.Println()
	}
}
