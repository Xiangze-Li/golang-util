package util

import "cmp"

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type SignedInteger interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// Abs returns the absolute value of integer n.
func Abs[T Integer](n T) T {
	if n < 0 {
		return -n
	}
	return n
}

// Sign returns -1 if n < 0, 1 if n > 0, and 0 if n == 0.
func Sign[T SignedInteger](n T) T {
	if n < 0 {
		return -1
	}
	if n > 0 {
		return 1
	}
	return 0
}

func gcd[T Integer](a, b T) T {
	if a < b {
		a, b = b, a
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func lcm[T Integer](a, b T) T {
	return a / GCD(a, b) * b
}

// GCD returns the greatest common divisor of all arguments.
func GCD[T Integer](a, b T, more ...T) T {
	g := gcd(a, b)
	for _, n := range more {
		g = gcd(g, n)
	}
	return g
}

// LCM returns the least common multiple of all arguments.
func LCM[T Integer](a, b T, more ...T) T {
	l := lcm(a, b)
	for _, n := range more {
		l = lcm(l, n)
	}
	return l
}

// Vec2I represents a point in 2D integer space.
type Vec2I[T Integer] struct {
	X, Y T
}

// NewVec2I converts [2]Integer to Vec2I[T].
func NewVec2I[T Integer](cord [2]T) Vec2I[T] {
	return Vec2I[T]{cord[0], cord[1]}
}

// Add returns the sum of two points.
func (p Vec2I[T]) Add(q Vec2I[T]) Vec2I[T] {
	return Vec2I[T]{p.X + q.X, p.Y + q.Y}
}

func (p Vec2I[T]) AddCord(q [2]T) Vec2I[T] {
	return Vec2I[T]{p.X + q[0], p.Y + q[1]}
}

// Sub returns the difference of two points.
func (p Vec2I[T]) Sub(q Vec2I[T]) Vec2I[T] {
	return Vec2I[T]{p.X - q.X, p.Y - q.Y}
}

// Mul returns the product of a point and an integer.
func (p Vec2I[T]) Mul(n T) Vec2I[T] {
	return Vec2I[T]{p.X * n, p.Y * n}
}

// Div returns the quotient of a point and an integer.
func (p Vec2I[T]) Div(n T) Vec2I[T] {
	return Vec2I[T]{p.X / n, p.Y / n}
}

// Neg returns the negative value of a point.
func (p Vec2I[T]) Neg() Vec2I[T] {
	return Vec2I[T]{-p.X, -p.Y}
}

// Less returns true if p is lexicographically less than q.
func (p Vec2I[T]) Less(rhs Vec2I[T]) bool {
	if p.X == rhs.X {
		return p.Y < rhs.Y
	}
	return p.X < rhs.X
}

func (p Vec2I[T]) Compare(rhs Vec2I[T]) int {
	if c := cmp.Compare(p.X, rhs.X); c != 0 {
		return c
	}
	return cmp.Compare(p.Y, rhs.Y)
}

type ByIndex[T Integer] []Vec2I[T]

func (a ByIndex[T]) Len() int           { return len(a) }
func (a ByIndex[T]) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByIndex[T]) Less(i, j int) bool { return a[i].Less(a[j]) }

type Vec3I[T Integer] struct {
	X, Y, Z T
}

func NewVec3I[T Integer](cord [3]T) Vec3I[T] {
	return Vec3I[T]{cord[0], cord[1], cord[2]}
}

func (p Vec3I[T]) Sub(r Vec3I[T]) Vec3I[T] {
	return Vec3I[T]{p.X - r.X, p.Y - r.Y, p.Z - r.Z}
}
