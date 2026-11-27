package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mahabubone/golang-journey/09-packages-and-workspaces/report"
)

func TestLine(t *testing.T) {
	tests := []struct {
		name  string
		label string
		value string
		want  string
	}{
		{name: "padded", label: "Hello World", value: "done", want: "Hello World  done"},
		{name: "long label", label: "Values And Types", value: "done", want: "Values And Types done"},
		// 12 label spaces plus the separator.
		{name: "empty", label: "", value: "-", want: "             -"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, report.Line(tt.label, tt.value))
		})
	}
}
