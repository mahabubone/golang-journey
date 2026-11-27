package main

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTotalArea(t *testing.T) {
	shapes := []Shape{Rectangle{3, 4}, Circle{2}, &Triangle{6, 4}}

	assert.InDelta(t, 12+4*math.Pi+12, totalArea(shapes), 0.0001)
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		name string
		in   Shape
		want string
	}{
		{name: "rectangle", in: Rectangle{3, 4}, want: "rectangle 3.0x4.0"},
		{name: "circle", in: Circle{2}, want: "circle r=2.0"},
		{name: "triangle pointer", in: &Triangle{6, 4}, want: "triangle 6.0x4.0"},
		{name: "nil", in: nil, want: "<nil shape>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, describe(tt.in))
		})
	}
}

func TestRadiusOf(t *testing.T) {
	r, ok := radiusOf(Circle{5})
	assert.InDelta(t, 5.0, r, 0.0001)
	assert.True(t, ok)

	r, ok = radiusOf(Rectangle{3, 4})
	assert.InDelta(t, 0.0, r, 0.0001)
	assert.False(t, ok)
}

func TestWriteAreas(t *testing.T) {
	var out strings.Builder
	shapes := []DescribedShape{Rectangle{3, 4}, Circle{2}}

	require.NoError(t, writeAreas(&out, shapes))
	assert.Contains(t, out.String(), "rectangle 3.0x4.0: 12.00")
	assert.Contains(t, out.String(), "circle r=2.0: 12.57")
}

func TestDescribedShapeComposition(t *testing.T) {
	var d DescribedShape = Rectangle{3, 4}

	assert.InDelta(t, 12.0, d.Area(), 0.0001)
	assert.Equal(t, "rectangle 3.0x4.0", d.String())
}

func TestPointerReceiverMethodSet(t *testing.T) {
	var s Shape = &Triangle{6, 4}

	assert.InDelta(t, 12.0, s.Area(), 0.0001)
	assert.Equal(t, "triangle 6.0x4.0", describe(s))
}

func TestNilInterfaceGotcha(t *testing.T) {
	var empty Shape
	assert.True(t, isNilShape(empty))

	// An interface holding a nil *Circle is not itself nil.
	var nilCircle *Circle
	var holding Shape = nilCircle
	assert.False(t, isNilShape(holding))
}
