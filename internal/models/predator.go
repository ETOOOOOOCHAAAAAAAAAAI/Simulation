package models

type Predator struct {
	Position
	HP     int
	Hunger int
}

func NewPredator(p Position) *Predator {
	return &Predator{
		Position: p,
		HP:       100,
		Hunger:   100,
	}
}

func (p *Predator) SetNewPos(pos Position) {
	p.Position = pos
}

func (p *Predator) TakeDamage(amount int) {
	p.HP -= amount
}

func (p *Predator) IsDead() bool {
	return p.HP <= 0
}

func (p Predator) String() string {
	return string(p.Type())
}
