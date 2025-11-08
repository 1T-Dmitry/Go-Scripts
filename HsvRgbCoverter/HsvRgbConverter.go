package main

import (
	"fmt"
	"math"
	"os"
)

type RGB struct {
	R, G, B uint8
}

type HSV struct {
	H, S, V float64
}

func RGBToHSV(rgb RGB) HSV {
	r := float64(rgb.R) / 255.0
	g := float64(rgb.G) / 255.0
	b := float64(rgb.B) / 255.0

	max := math.Max(math.Max(r, g), b)
	min := math.Min(math.Min(r, g), b)

	v := max

	var s float64
	if max == 0 {
		s = 0
	} else {
		s = (max - min) / max
	}

	var h float64
	delta := max - min

	if delta == 0 {
		h = 0
	} else {
		switch max {
		case r:
			h = (g - b) / delta
		case g:
			h = 2 + (b-r)/delta
		case b:
			h = 4 + (r-g)/delta
		}
	}

	h *= 60
	if h < 0 {
		h += 360
	}

	return HSV{H: h, S: s * 100, V: v * 100}
}

func HSVToRGB(hsv HSV) RGB {
	h := hsv.H
	s := hsv.S / 100.0
	v := hsv.V / 100.0

	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c

	var r, g, b float64

	switch {
	case h >= 0 && h < 60:
		r, g, b = c, x, 0
	case h >= 60 && h < 120:
		r, g, b = x, c, 0
	case h >= 120 && h < 180:
		r, g, b = 0, c, x
	case h >= 180 && h < 240:
		r, g, b = 0, x, c
	case h >= 240 && h < 300:
		r, g, b = x, 0, c
	case h >= 300 && h < 360:
		r, g, b = c, 0, x
	default:
		r, g, b = 0, 0, 0
	}

	r = (r + m) * 255
	g = (g + m) * 255
	b = (b + m) * 255

	return RGB{
		R: uint8(math.Round(r)),
		G: uint8(math.Round(g)),
		B: uint8(math.Round(b)),
	}
}

func (rgb RGB) String() string {
	return fmt.Sprintf("RGB(%d, %d, %d)", rgb.R, rgb.G, rgb.B)
}

func (hsv HSV) String() string {
	return fmt.Sprintf("HSV(%.1f°, %.1f%%, %.1f%%)", hsv.H, hsv.S, hsv.V)
}

func main() {
	fmt.Println("1. RGB\n2. HSV")

	var choice string
	fmt.Fscan(os.Stdin, &choice)

	if choice == "1" {
		var rgb RGB

		fmt.Print("R: ")
		fmt.Fscan(os.Stdin, &rgb.R)

		fmt.Print("G: ")
		fmt.Fscan(os.Stdin, &rgb.G)

		fmt.Print("B: ")
		fmt.Fscan(os.Stdin, &rgb.B)

		hsv := RGBToHSV(rgb)
		fmt.Printf("%s -> %s\n", rgb, hsv)
	} else {
		var hsv HSV

		fmt.Print("H: ")
		fmt.Fscan(os.Stdin, &hsv.H)

		fmt.Print("S: ")
		fmt.Fscan(os.Stdin, &hsv.S)

		fmt.Print("V: ")
		fmt.Fscan(os.Stdin, &hsv.V)

		rgb := HSVToRGB(hsv)
		fmt.Printf("%s -> %s\n", hsv, rgb)
	}
}
