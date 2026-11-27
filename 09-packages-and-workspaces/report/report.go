// Package report formats simple label/value lines.
package report

import "strings"

const labelWidth = 12

// Line formats a padded label followed by a value.
func Line(label, value string) string {
	return align(label, labelWidth) + " " + value
}

// align pads short strings with spaces and leaves long ones unchanged.
func align(s string, width int) string {
	if len(s) >= width {
		return s
	}

	return s + strings.Repeat(" ", width-len(s))
}
