package main

import (
	"image/color"
	"testing"
)

func TestColorCmpRGBOrder(t *testing.T) {
	ordered := []color.RGBA{
		{0, 0, 0, 255},
		{0, 0, 255, 255},
		{0, 255, 0, 255},
		{255, 0, 0, 255},
		{255, 255, 255, 255},
	}
	for i, left := range ordered {
		for j, right := range ordered {
			if got := colorCmp(left, right); got != (i < j) {
				t.Errorf("colorCmp(%v, %v) = %v, want %v", left, right, got, i < j)
			}
		}
	}
}
