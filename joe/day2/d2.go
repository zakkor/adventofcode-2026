package day2

var lut = ['z']int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func p1(in string) int {
	pos, tot := lut['r'], 0
	for _, c := range []byte(in) {
		dest := lut[c]
		if dest <= pos {
			dest += 6
		}

		tot = tot + dest - pos
		pos = lut[c]
	}

	return tot
}
