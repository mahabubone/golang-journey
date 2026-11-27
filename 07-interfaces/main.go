// Package main explores interfaces: implicit satisfaction, composition,
// standard library interfaces, type switches, and the nil gotcha.
package main

import (
	"fmt"
	"io"
	"math"
	"strings"
)

// Shape is satisfied by any type with an Area method. No declaration needed.
type Shape interface {
	Area() float64
}

// DescribedShape composes Shape with fmt.Stringer.
type DescribedShape interface {
	Shape
	fmt.Stringer
}

// Compile-time checks: each assigned type must satisfy the interface.
var (
	_ Shape          = Rectangle{}
	_ Shape          = Circle{}
	_ Shape          = &Triangle{}
	_ DescribedShape = Rectangle{}
)

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) String() string {
	return fmt.Sprintf("rectangle %.1fx%.1f", r.Width, r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) String() string {
	return fmt.Sprintf("circle r=%.1f", c.Radius)
}

// Triangle uses a pointer receiver, so only *Triangle has Area in its method set.
type Triangle struct {
	Base, Height float64
}

func (t *Triangle) Area() float64 {
	return t.Base * t.Height / 2
}

// totalArea accepts anything with Area — the caller decides the concrete type.
func totalArea(shapes []Shape) float64 {
	total := 0.0

	for _, s := range shapes {
		total += s.Area()
	}

	return total
}

// describe uses a type switch to inspect the concrete value behind an interface.
func describe(s Shape) string {
	switch v := s.(type) {
	case Rectangle:
		return v.String()
	case Circle:
		return v.String()
	case *Triangle:
		return fmt.Sprintf("triangle %.1fx%.1f", v.Base, v.Height)
	case nil:
		return "<nil shape>"
	default:
		return "unknown shape"
	}
}

// radiusOf uses the comma-ok form of a type assertion.
func radiusOf(s Shape) (float64, bool) {
	c, ok := s.(Circle)
	if !ok {
		return 0, false
	}

	return c.Radius, true
}

// writeAreas takes io.Writer, a small interface from the standard library.
func writeAreas(w io.Writer, shapes []DescribedShape) error {
	for _, s := range shapes {
		if _, err := fmt.Fprintf(w, "%s: %.2f\n", s, s.Area()); err != nil {
			return err
		}
	}

	return nil
}

func isNilShape(s Shape) bool {
	return s == nil
}

func main() {
	shapes := []Shape{Rectangle{3, 4}, Circle{2}, &Triangle{6, 4}}
	fmt.Println("total area:", totalArea(shapes))

	for _, s := range shapes {
		fmt.Println(describe(s))
	}

	var out strings.Builder
	described := []DescribedShape{Rectangle{3, 4}, Circle{2}}
	if err := writeAreas(&out, described); err != nil {
		fmt.Println("write failed:", err)
	}
	fmt.Print(out.String())

	r, ok := radiusOf(shapes[1])
	fmt.Printf("radius assertion: %.1f, %t\n", r, ok)

	var empty Shape
	fmt.Println("empty interface is nil:", isNilShape(empty))

	var nilCircle *Circle
	fmt.Println("interface holding (*Circle)(nil) is nil:", isNilShape(nilCircle))
}
