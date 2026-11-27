// Package main shows how packages, exports, and the workspace fit together.
package main

import (
	"fmt"
	"strings"

	"github.com/mahabubone/golang-journey/09-packages-and-workspaces/internal/textutil"
	"github.com/mahabubone/golang-journey/09-packages-and-workspaces/report"
)

var topics = []string{"hello world", "values and types", "packages and workspaces"}

// buildReport combines two packages without knowing their internals.
func buildReport(items []string) string {
	var b strings.Builder

	for _, item := range items {
		b.WriteString(report.Line(textutil.Title(item), "done"))
		b.WriteString("\n")
	}

	return b.String()
}

func main() {
	fmt.Print(buildReport(topics))
}
