package day2

import (
	"sort"
)

var lut = ['z']int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

var rlut = [7]byte{
	1: 'r',
	2: 'o',
	3: 'y',
	4: 'g',
	5: 'b',
	6: 'v',
}

func dist(pos int, c byte) int {
	dest := lut[c]
	if dest <= pos {
		dest += 6
	}

	return dest - pos
}

func p1(in string) int {
	pos, tot := lut['r'], 0
	for _, c := range []byte(in) {
		tot = tot + dist(pos, c)
		pos = lut[c]
	}

	return tot
}

func p2_simple(in []byte) int {
	sort.Slice(in, func(i, j int) bool {
		return dist(lut['r'], in[i]) > dist(lut['r'], in[j])
	})

	return p1(string(in))
}

func p2(in string) int {
	pos, tot := lut['r'], 0
	m := make(map[int]int, 6)
	for _, c := range []byte(in) {
		m[lut[c]]++
	}

	for range in {
		np := pos
		for cand := 7; cand >= 0; cand-- {
			freq := m[cand%6]
			if freq > 0 {
				np = cand % 6
				break
			}
		}

		tot += dist(pos, rlut[np])
		pos = np
		m[np]--
	}

	return tot
}
