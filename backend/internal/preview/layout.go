package preview

// Width and Height are the preview image's size in px.
const (
	Width  = 1200
	Height = 630
)

// Box is a rectangle in px on the preview canvas.
type Box struct {
	X, Y, W, H int
}

// Lines are the line counts the dare and the target broke into, each 1 or 2.
type Lines struct {
	Dare, Target int
}

// Boxes are the preview's boxes: the medallion left, the text stack in the right column.
type Boxes struct {
	Medallion Box
	Score     Box
	InARow    Box
	Wordmark  Box
	Dare      []Box
	Target    []Box
	Host      Box
}

const (
	medallionX = 330
	medallionY = 315
	// The disc, its surface ring and its rule ring, as radii.
	discRadius    = 200
	surfaceRadius = discRadius + 27
	ruleRadius    = surfaceRadius + 5
	// scoreWidth is the width the score shrinks to fit.
	scoreWidth = 340

	columnX     = 600
	columnWidth = 1140 - columnX
	gap         = 28

	// Start sizes in px. A line's box is its start size × 1.2, rounded; a shrunk line keeps it.
	wordmarkSize = 40
	dareSize     = 56
	targetSize   = 36
	hostSize     = 30
	scoreSize    = 194
	inARowSize   = 40

	wordmarkHeight = 48
	dareHeight     = 67
	targetHeight   = 43
	hostHeight     = 36
	// The score's line height is 0.85.
	scoreHeight  = 165
	inARowHeight = 48
)

// Layout returns the boxes for the line counts the dare and the target broke into.
func Layout(lines Lines) Boxes {
	stack := wordmarkHeight + lines.Dare*dareHeight + lines.Target*targetHeight + hostHeight + 3*gap
	y := (Height - stack) / 2
	text := func(h int) Box {
		b := Box{X: columnX, Y: y, W: columnWidth, H: h}
		y += h
		return b
	}
	b := Boxes{Wordmark: text(wordmarkHeight)}
	y += gap
	for range lines.Dare {
		b.Dare = append(b.Dare, text(dareHeight))
	}
	y += gap
	for range lines.Target {
		b.Target = append(b.Target, text(targetHeight))
	}
	y += gap
	b.Host = text(hostHeight)

	b.Medallion = Box{X: medallionX - ruleRadius, Y: medallionY - ruleRadius, W: 2 * ruleRadius, H: 2 * ruleRadius}
	scoreTop := medallionY - (scoreHeight+inARowHeight)/2
	b.Score = Box{X: medallionX - scoreWidth/2, Y: scoreTop, W: scoreWidth, H: scoreHeight}
	b.InARow = Box{X: medallionX - scoreWidth/2, Y: scoreTop + scoreHeight, W: scoreWidth, H: inARowHeight}
	return b
}
