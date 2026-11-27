package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildReport(t *testing.T) {
	want := "Hello World  done\n" +
		"Values And Types done\n" +
		"Packages And Workspaces done\n"

	assert.Equal(t, want, buildReport(topics))
}

func TestBuildReportEmpty(t *testing.T) {
	assert.Empty(t, buildReport(nil))
}
