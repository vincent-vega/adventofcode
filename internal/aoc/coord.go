package aoc

type Point2D struct {
	X, Y int
}

func (p Point2D) Add(q Point2D) Point2D {
	return Point2D{X: p.X + q.X, Y: p.Y + q.Y}
}

func (p Point2D) Sub(q Point2D) Point2D {
	return Point2D{X: p.X - q.X, Y: p.Y - q.Y}
}

func Adj(p Point2D, memo map[Point2D][]Point2D) []Point2D {
	if v, ok := memo[p]; ok {
		return v
	}
	var v []Point2D
	deltaX, deltaY := []int{-1, 0, 1}, []int{-1, 0, 1}
	for _, dx := range deltaX {
		for _, dy := range deltaY {
			if Abs(dx) != Abs(dy) {
				v = append(v, p.Add(Point2D{dx, dy}))
			}
		}
	}
	memo[p] = v
	return v
}
