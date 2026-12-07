package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// renderBox draws rows inside a rounded box across the full width, with title
// set into the top border. Each row is clipped or padded to the inner width
// (the width minus two border cells and one space of padding on each side).
// It returns nil when the width cannot hold a box.
func renderBox(th theme, title string, rows []string, width int) []string {
	inner := width - 4
	if inner < 1 {
		return nil
	}
	title = " " + title + " "
	fill := max(width-3-lipgloss.Width(title), 0) // Two corners and the lead-in bar
	lines := make([]string, 0, len(rows)+2)
	lines = append(lines, clip(th.border.Render(cornerTL+barH)+th.group.Render(title)+
		th.border.Render(strings.Repeat(barH, fill)+cornerTR), width))

	side := th.border.Render(barV)
	for _, r := range rows {
		lines = append(lines, side+" "+pad(clip(r, inner), inner, false)+" "+side)
	}
	return append(lines, th.border.Render(cornerBL+strings.Repeat(barH, width-2)+cornerBR))
}

// boxInner is the width left for content inside a box of the given width.
func boxInner(width int) int { return max(width-4, 1) }
