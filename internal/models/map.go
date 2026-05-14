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

func (m *WorldMap) Move(from, to Position) bool {
	entity, exists := m.Entities[from]
	if !exists {
		return false
	}
	movable, ok := entity.(Movable)
	if !ok {
		return false
	}
	delete(m.Entities, from)
	movable.SetNewPos(to)
	m.Entities[to] = entity
	return true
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

type Movable interface {
	Occupier
	SetNewPos(p Position)
}

type Vulnerable interface {
	TakeDamage(amount int)
	IsDead() bool
}

type Grass struct {
	Position
}
type Rock struct {
	Position
}

type Skull struct {
	Position
}
type EntityType string

const (
	GrassType     EntityType = "GRASS"
	RockType      EntityType = "ROCK"
	PredatorType  EntityType = "PREDATOR"
	HerbivoreType EntityType = "HERBIVORE"
	SkullType     EntityType = "SKULL"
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

func (s *Skull) Type() EntityType {
	return SkullType
}

func NewGrass(p Position) *Grass {
	return &Grass{
		Position: p,
	}
}

func NewSkull(p Position) *Skull {
	return &Skull{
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

func (s Skull) String() string { return string(s.Type()) }
