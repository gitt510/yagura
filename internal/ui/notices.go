package ui

import (
	"strconv"
)

// notice is one standing message for the notices panel: a condition that holds
// until something changes (a root that does not resolve, a fetch that failed),
// not the outcome of a single key press, which goes to the status bar instead.
type notice struct {
	tag  string // Short level label, such as warn
	text string
}

// maxNotices is how many notices the panel lists before folding the rest into
// a "+N more" line, so a burst of failures cannot push the tables off screen.
const maxNotices = 3

// renderNotices draws the notices panel, a box titled with the count. It
// returns nil when there is nothing to show, so the panel takes no room.
func renderNotices(th theme, ns []notice, width int) []string {
	if len(ns) == 0 {
		return nil
	}
	shown := ns
	if len(ns) > maxNotices {
		// Keep a row for the fold line, so the panel never grows past
		// maxNotices content rows
		shown = ns[:maxNotices-1]
	}
	tagW := 0
	for _, n := range shown {
		tagW = max(tagW, len(n.tag))
	}
	rows := make([]string, 0, maxNotices)
	for _, n := range shown {
		rows = append(rows, th.warnNote.Render(pad(n.tag, tagW, false)+"  "+n.text))
	}
	if rest := len(ns) - len(shown); rest > 0 {
		rows = append(rows, th.hint.Render("+"+strconv.Itoa(rest)+" more"))
	}
	return renderBox(th, "notices ("+strconv.Itoa(len(ns))+")", rows, width)
}
