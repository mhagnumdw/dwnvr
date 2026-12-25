package area

import "github.com/mhagnumdw/dwnvr/internal/message"

// What this package says to the screen (see package message). Point `position`
// counts from 1.
var (
	msgTooFewPoints  = message.Define("areaTooFewPoints", "the area needs at least {min} points, got {count}")
	msgTooManyPoints = message.Define("areaTooManyPoints", "the area takes up to {max} points, got {count}")
	msgPointOutside  = message.Define("areaPointOutside", "point {position} ({x}, {y}) is outside the frame: the coordinates go from 0 to 1")
	msgUnknownRule   = message.Define("ruleUnknown", "unknown area rule: \"{rule}\"")
)
