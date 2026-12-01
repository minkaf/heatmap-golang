package main

import "fmt"

type IntOrUint32 interface {
	~int | ~uint32
}

type color[T IntOrUint32] struct {
	r T
	g T
	b T
}

func newColor[T IntOrUint32](r, g, b T) color[T] {
	return color[T]{
		r: r,
		g: g,
		b: b,
	}
}

func (c color[T]) normalize(val float32) color[T] {
	r := T(float32(c.r) * val)
	g := T(float32(c.g) * val)
	b := T(float32(c.b) * val)
	return newColor(r, g, b)
}

func setForegroundColor[T IntOrUint32](c color[T]) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", c.r, c.g, c.b)
}

func setBackgroundColor[T IntOrUint32](c color[T]) string {
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c.r, c.g, c.b)
}

func setColor[T IntOrUint32](fg, bg color[T]) string {
	return fmt.Sprintf("%s%s", setForegroundColor(fg), setBackgroundColor(bg))
}

func getHalfBlock[T IntOrUint32](fg, bg color[T]) string {
	half_blocks := "▀"
	colored := fmt.Sprintf("%s%s\x1b[0m", setColor(fg, bg), half_blocks)
	return colored
}
