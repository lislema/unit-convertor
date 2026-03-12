package engine

type Dimension struct {
	L     int // length
	M     int // mass
	T     int // time
	I     int // electric current
	Theta int // temperature
}

// SameDimension compares two Dimensions for equality.
func SameDimension(a, b Dimension) bool {
	return a.L == b.L &&
		a.M == b.M &&
		a.T == b.T &&
		a.I == b.I &&
		a.Theta == b.Theta
}
