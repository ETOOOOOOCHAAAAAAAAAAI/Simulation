package models

type Position struct {
	X, Y int
}

func (p Position) Pos() Position {
	return p
}
