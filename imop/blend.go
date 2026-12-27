// Package imop implements the Porter-Duff composition operations
// used for mixing a graphic element with its backdrop.
// Porter and Duff presented in their paper 12 different composition operation,
// but the image/draw core package implements only the source-over-destination and source.
// This package is aimed to overcome the missing composite operations.

// It is mainly used to debug the seam carving operation correctness
// with face detection and image mask enabled.
// When the GUI mode and the debugging option is activated it will show
// the image mask and the detected faces rectangles in a distinct color.
package imop

import (
	"fmt"
	"math"

	"github.com/esimov/caire/common"
)

type BlendType int

const (
	Normal BlendType = iota
	Darken
	Lighten
	Multiply
	Screen
	Overlay
	SoftLight
	HardLight
	ColorDodge
	ColorBurn
	Difference
	Exclusion

	// Non-separable blend modes
	Hue
	Saturation
	ColorMode
	Luminosity
)

// Blend struct contains the currently active blend mode and all the supported blend modes.
type Blend struct {
	CurrentOp BlendType
	Modes     []BlendType
}

// Color represents the RGB channel of a specific color.
type Color struct {
	R, G, B float64
}

// NewBlend instantiates a new Blend.
func NewBlend() *Blend {
	return &Blend{
		Modes: []BlendType{
			Normal, Darken, Lighten, Multiply,
			Screen, Overlay, SoftLight, HardLight,
			ColorDodge, ColorBurn, Difference, Exclusion,
			Hue, Saturation, ColorMode, Luminosity,
		},
	}
}

// Set activate one of the supported blend modes.
func (bl *Blend) Set(blendType BlendType) error {
	if common.Contains(bl.Modes, blendType) {
		bl.CurrentOp = blendType
		return nil
	}

	return fmt.Errorf("unsupported blend mode")
}

// Get returns the active blend mode.
func (bl *Blend) Get() BlendType {
	return bl.CurrentOp
}

// Lum gets the luminosity of a color.
func (bl *Blend) Lum(rgb Color) float64 {
	return 0.3*rgb.R + 0.59*rgb.G + 0.11*rgb.B
}

// SetLum set the luminosity on a color.
func (bl *Blend) SetLum(rgb Color, l float64) Color {
	delta := l - bl.Lum(rgb)
	return bl.clip(Color{
		rgb.R + delta,
		rgb.G + delta,
		rgb.B + delta,
	})
}

// clip clips the channels of a color between certain min and max values.
func (bl *Blend) clip(rgb Color) Color {
	r, g, b := rgb.R, rgb.G, rgb.B

	l := bl.Lum(rgb)
	min := common.Min(r, g, b)
	max := common.Max(r, g, b)

	if min < 0 {
		r = l + (((r - l) * l) / (l - min))
		g = l + (((g - l) * l) / (l - min))
		b = l + (((b - l) * l) / (l - min))
	}
	if max > 1 {
		r = l + (((r - l) * (1 - l)) / (max - l))
		g = l + (((g - l) * (1 - l)) / (max - l))
		b = l + (((b - l) * (1 - l)) / (max - l))
	}

	return Color{R: r, G: g, B: b}
}

// Sat gets the saturation of a color.
func (bl *Blend) Sat(rgb Color) float64 {
	return common.Max(rgb.R, rgb.G, rgb.B) - common.Min(rgb.R, rgb.G, rgb.B)
}

// SetSat scales the RGB channels so the minimum is zero and the maximum is s.
func (bl *Blend) SetSat(rgb Color, s float64) Color {
	lo := min(rgb.R, rgb.G, rgb.B)
	hi := max(rgb.R, rgb.G, rgb.B)
	if hi == lo {
		return Color{}
	}

	scale := func(v float64) float64 {
		if v == hi {
			return s
		}
		return (v - lo) * s / (hi - lo)
	}
	return Color{R: scale(rgb.R), G: scale(rgb.G), B: scale(rgb.B)}
}

// Applies the alpha blending formula for a blend operation.
// See: https://www.w3.org/TR/compositing-1/#blending
func (bl *Blend) AlphaCompose(
	backdropAlpha,
	sourceAlpha,
	compositeAlpha,
	backdropColor,
	sourceColor,
	compositeColor float64,
) float64 {
	return ((1 - sourceAlpha/compositeAlpha) * backdropColor) +
		(sourceAlpha / compositeAlpha *
			math.Round((1-backdropAlpha)*sourceColor+backdropAlpha*compositeColor))
}
