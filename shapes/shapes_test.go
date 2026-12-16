package shapes

import "testing"

func TestTriangle345(t *testing.T) {
	triangle := Triangle{SideA: 3, SideB: 4, SideC: 5}
	if got := triangle.Area(); got != 6 {
		t.Fatalf("Area() = %v, want 6", got)
	}
	if got := triangle.Perimeter(); got != 12 {
		t.Fatalf("Perimeter() = %v, want 12", got)
	}
}

func TestInvalidTriangle(t *testing.T) {
	triangle := Triangle{SideA: 1, SideB: 2, SideC: 5}
	if triangle.Area() != 0 || triangle.Perimeter() != 0 {
		t.Fatal("invalid triangle should return zero area and perimeter")
	}
}
