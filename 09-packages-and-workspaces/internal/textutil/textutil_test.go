package textutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTitle(t *testing.T) {
	assert.Equal(t, "Hello World", Title("hello world"))
	assert.Equal(t, "Go", Title("GO"))
	assert.Equal(t, "", Title("   "))
}

func TestCleanIsPrivateToThisPackage(t *testing.T) {
	assert.Equal(t, "a b c", clean("  a   b\n c  "))
}

func TestNormalize(t *testing.T) {
	assert.Equal(t, "Hello World", Normalize("  hello   WORLD "))
}
