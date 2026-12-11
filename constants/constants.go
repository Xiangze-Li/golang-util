//nolint:gochecknoglobals // constants
package c

// Direction is a direction in 2D space.
type Direction byte

// Directions in 2D space. Index `i` grows South, index `j` grows East.
const (
	N Direction = 1 << iota
	E
	S
	W
	NE           = N | E
	SE           = S | E
	NW           = N | W
	SW           = S | W
	C  Direction = 0
)

// Delta8 is a map of 8 directions to their index delta.
var Delta8 = map[Direction][2]int{ //nolint:exhaustive // ...
	N:  {-1, 0},
	NE: {-1, 1},
	E:  {0, 1},
	SE: {1, 1},
	S:  {1, 0},
	SW: {1, -1},
	W:  {0, -1},
	NW: {-1, -1},
}

var Delta9 = [9][2]int{
	Delta8[NW], Delta8[N], Delta8[NE],
	Delta8[W],
	{0, 0},
	Delta8[E],
	Delta8[SW], Delta8[S], Delta8[SE],
}

// Delta4 is a map of 4 directions to their index delta.
var Delta4 = map[Direction][2]int{ //nolint:exhaustive // ...
	N: {-1, 0},
	E: {0, 1},
	S: {1, 0},
	W: {0, -1},
}

// Opposite maps a direction to its opposite direction.
var Opposite = map[Direction]Direction{ //nolint:exhaustive // ...
	N:  S,
	E:  W,
	S:  N,
	W:  E,
	NE: SW,
	SE: NW,
	NW: SE,
	SW: NE,
}

// ConvertFromUDLR converts a byte of U/D/L/R to a Direction.
var ConvertFromUDLR = map[byte]Direction{
	'U': N,
	'D': S,
	'L': W,
	'R': E,
}
