package detect

import "github.com/mhagnumdw/dwnvr/internal/message"

// What this package says to the screen (see package message).
var msgTimeout = message.Define("detectorTimeout", "didn't answer in {seconds} s")
