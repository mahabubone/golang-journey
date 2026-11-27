package textutil_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mahabubone/golang-journey/09-packages-and-workspaces/internal/textutil"
)

// An external test package can see only exported identifiers. Calling clean
// from here would not compile — that is the point of the unexported name.
func TestTitleFromOutside(t *testing.T) {
	assert.Equal(t, "Packages And Workspaces", textutil.Title("packages and workspaces"))
	assert.Equal(t, "A B", textutil.Normalize("  a   b "))
}
