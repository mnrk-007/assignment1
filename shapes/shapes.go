package shapes

import (
	"fmt"
	"io"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct{ Width, Height float64 }

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

type Circle struct{ Radius float64 }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

type Square struct{ Side float64 }

func (s Square) Area() float64      { return s.Side * s.Side }
func (s Square) Perimeter() float64 { return 4 * s.Side }

type Triangle struct{ SideA, SideB, SideC float64 }

func (t Triangle) valid() bool {
	return t.SideA > 0 && t.SideB > 0 && t.SideC > 0 && t.SideA+t.SideB > t.SideC && t.SideA+t.SideC > t.SideB && t.SideB+t.SideC > t.SideA
}
func (t Triangle) Area() float64 {
	if !t.valid() {
		return 0
	}
	s := (t.SideA + t.SideB + t.SideC) / 2
	return math.Sqrt(s * (s - t.SideA) * (s - t.SideB) * (s - t.SideC))
}
func (t Triangle) Perimeter() float64 {
	if !t.valid() {
		return 0
	}
	return t.SideA + t.SideB + t.SideC
}

func Run(out io.Writer) {
	var all []Shape = []Shape{
		Rectangle{Width: 3, Height: 4}, Circle{Radius: 1}, Square{Side: 2}, Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	fmt.Fprintln(out, "=== Shapes ===")
	for _, shape := range all {
		fmt.Fprintf(out, "%-11T area: %6.2f   perimeter: %6.2f\n", shape, shape.Area(), shape.Perimeter())
	}
}
