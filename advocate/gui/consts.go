// Copyright (c) 2026 Erik Kassubek
//
// File: consts.go
// Brief: Constants for gui
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

//go:build gui

package gui

import "fyne.io/fyne/v2"

var screenWidth float32 = 0
var screenHight float32 = 0
var windowSize = fyne.NewSize(1920, 1080)

var secondaryWindowSize fyne.Size

const scaleSecondaryWindow float32 = 0.8

func setConsts() {
	size := win.window.Canvas().Size()
	screenWidth = float32(size.Width)
	screenHight = float32(size.Height)

	secondaryWindowSize = fyne.NewSize(scaleSecondaryWindow*screenWidth, scaleSecondaryWindow*screenHight)
}
