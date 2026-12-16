package main

const (
	wmszLeft        = 1
	wmszRight       = 2
	wmszTop         = 3
	wmszTopLeft     = 4
	wmszTopRight    = 5
	wmszBottom      = 6
	wmszBottomLeft  = 7
	wmszBottomRight = 8
)

// windowSizeForScreen returns the ideal 4:3 window size, fitting the given
// logical screen size with room for the taskbar. The width is at most 1200
// (comfortable default) and at least 960; height is always width*3/4.
func windowSizeForScreen(screenWidth, screenHeight int) (int, int) {
	const (
		idealWidth    = 1200
		minimumWidth  = 960
		minimumHeight = 720
		horizontalGap = 48
		verticalGap   = 64
	)
	maxWidth := screenWidth - horizontalGap
	maxHeight := screenHeight - verticalGap
	if maxWidth < minimumWidth {
		maxWidth = minimumWidth
	}
	if maxHeight < minimumHeight {
		maxHeight = minimumHeight
	}
	width := idealWidth
	if width > maxWidth {
		width = maxWidth
	}
	height := width * 3 / 4
	if height > maxHeight {
		width = maxHeight * 4 / 3
		height = width * 3 / 4
	}
	if width < minimumWidth {
		width = minimumWidth
	}
	width = width / 4 * 4 // keep exact integer 4:3
	return width, width * 3 / 4
}

// constrainWindowRectToFourThree adjusts an in-flight drag rectangle to 4:3.
// For top/bottom-only drags the height is authoritative; otherwise width is.
func constrainWindowRectToFourThree(edge uintptr, left, top, right, bottom int32) (int32, int32, int32, int32) {
	if right <= left || bottom <= top {
		return left, top, right, bottom
	}
	centre := (left + right) / 2
	if edge == wmszTop || edge == wmszBottom {
		// Pure vertical drag: height is authoritative, keep the horizontal centre.
		height := int(bottom - top)
		width := ((height*4/3 + 2) / 4) * 4
		if width < 4 {
			width = 4
		}
		height = width * 3 / 4
		left = centre - int32(width/2)
		right = left + int32(width)
		if edge == wmszTop {
			top = bottom - int32(height)
		} else {
			bottom = top + int32(height)
		}
		return left, top, right, bottom
	}
	// Width is authoritative for horizontal and corner drags; snap to a width
	// divisible by 4 so the height is an exact integer and 4:3 stays exact.
	width := ((int(right-left) + 2) / 4) * 4
	if width < 4 {
		width = 4
	}
	right = left + int32(width)
	height := width * 3 / 4
	switch edge {
	case wmszTop, wmszTopLeft, wmszTopRight:
		top = bottom - int32(height)
	default:
		bottom = top + int32(height)
	}
	return left, top, right, bottom
}
