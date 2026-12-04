package day3

type point struct{ col, row int }

func (p point) diff(q point) point {
	return point{
		col: p.col - q.col,
		row: p.row - q.row,
	}
}

func (p point) add(vector point) point {
	return point{
		col: p.col + vector.col,
		row: p.row + vector.row,
	}
}

func (p point) rotate() point {
	return point{p.row, -p.col}
}

func p1(in []string) int {
	points := make(map[point]struct{})
	for row, line := range in {
		for col, r := range line {
			if r == '#' {
				points[point{col, row}] = struct{}{}
			}
		}
	}

	sum := 0
	for topRow, line := range in {
		for leftCol := 0; leftCol < len(line); leftCol++ {
			for rightCol := leftCol; rightCol < len(line); rightCol++ {
				if leftCol == rightCol || line[leftCol] != '#' || line[rightCol] != '#' {
					continue
				}

				botRow := topRow + rightCol - leftCol
				_, hasBottomLeft := points[point{
					row: botRow,
					col: leftCol,
				}]

				_, hasBottomRight := points[point{
					row: botRow,
					col: rightCol,
				}]

				if hasBottomLeft && hasBottomRight {
					sum++
				}
			}
		}
	}

	return sum
}

func p2(in []string) int {
	trees := make([]point, 0, len(in))
	points := make(map[point]struct{}, len(in))
	for row, line := range in {
		for col, r := range line {
			if r == '#' {
				points[point{col, row}] = struct{}{}
				trees = append(trees, point{col, row})
			}
		}
	}

	squares := 0
	for i, a := range trees {
		for _, b := range trees[i+1:] {
			if b.col <= a.col {
				continue
			}

			vector := a.diff(b)

			_, hasLeftCorner := points[a.add(vector.rotate())]
			_, hasRightCorner := points[b.add(vector.rotate())]
			if hasLeftCorner && hasRightCorner {
				squares++
			}
		}
	}

	return squares
}
