package day3

func p1(in []string) int {
	type point struct{ col, row int }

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
