// Package visioncut provides macOS native offline foreground subject cutout
// via Apple's Vision framework (VNGenerateForegroundInstanceMaskRequest).
package visioncut

// Cutout removes background from garment/footwear photos using macOS Vision.
//
//mygo:native
type Cutout interface {
	// Supported reports whether native foreground cutout is available on this OS version.
	Supported() bool
	// RemoveBackground takes an input image file path, removes the background,
	// trims excess transparent margins with balanced padding, and writes a PNG to outputPath.
	RemoveBackground(inputPath string, outputPath string) error
}
