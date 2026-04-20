package models

import "errors"

type WorldMap struct {
	Width, Height int
	Entities      map[Position]Occupier
}

func (m *WorldMap) Set(p Position, e Occupier) error {
	if p.X < 0 || p.X > m.Width || p.Y < 0 || p.Y > m.Height {
		return errors.New("за границу")
	}
	m.Entities[p] = e
	return nil
}

func (m *WorldMap) Remove(p Position) {
	delete(m.Entities, p)
}

func (m *WorldMap) IsEmpty(p Position) bool {
	_, occupied := m.Entities[p]
	return !occupied
}

type Occupier interface {
	Type() EntityType
	Pos() Position
}

type Vulnerable interface {
	TakeDamage(amount int)
	IsDead() bool
}

type Tree struct {
	Position
}
type Void struct {
	Position
}
type Grass struct {
	Position
}
type Rock struct {
	Position
}
type EntityType string

const (
	GrassType     EntityType = "GRASS"
	RockType      EntityType = "ROCK"
	TreeType      EntityType = "TREE"
	PredatorType  EntityType = "PREDATOR"
	HerbivoreType EntityType = "HERBIVORE"
	VoidType      EntityType = "."
)

func (g *Grass) Type() EntityType {
	return GrassType
}

func (r *Rock) Type() EntityType {
	return RockType
}

func (p *Predator) Type() EntityType {
	return PredatorType
}

func (h *Herbivore) Type() EntityType {
	return HerbivoreType
}

func (t *Tree) Type() EntityType {
	return TreeType
}

func (v *Void) Type() EntityType { return VoidType }

func NewVoid(p Position) *Void {
	return &Void{
		Position: p,
	}
}

func NewGrass(p Position) *Grass {
	return &Grass{
		Position: p,
	}
}

func NewRock(p Position) *Rock {
	return &Rock{
		Position: p,
	}
}

func (g Grass) String() string {
	return string(g.Type())
}

func (r Rock) String() string {
	return string(r.Type())
}

func (v Void) String() string {
	return string(v.Type())
}

func (t Tree) String() string {
	return string(t.Type())
}
