package models

type Herbivore struct {
	Position
	HP     int
	Hunger int
}

func NewHerbivore(p Position) *Herbivore {
	return &Herbivore{
		Position: p,
		HP:       100,
		Hunger:   100,
	}
}

func (h *Herbivore) SetNewPos(p Position) {
	h.Position = p
}

func (h *Herbivore) TakeDamage(amount int) {
	h.HP -= amount
}

func (h *Herbivore) IsDead() bool {
	return h.HP <= 0
}

func (h Herbivore) String() string {
	return string(h.Type())
}
