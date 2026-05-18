package coordinate

import "fmt"

type Point struct {
	X int
	Y int
}

func (p *Point) Scale(v int) {
	p.X *= v
	p.Y *= v
}

func (p *Point) Translate(d int) {
	p.X += d
	p.Y += d
}

func (p Point) String() string {
	return fmt.Sprintf("(%d, %d)", p.X, p.Y)
}

func AddPoint(p1, p2 Point) Point {
	return Point{p1.X + p2.X, p1.Y + p2.Y}
}
