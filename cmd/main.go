package main

import (
	"Simulation/internal/actions"
	"Simulation/internal/models"
	"Simulation/internal/render"
)

func main() {
	world := &models.WorldMap{
		Width:    10,
		Height:   10,
		Entities: make(map[models.Position]models.Occupier),
	}
	sim := render.Simulation{
		Map: world,
		InitActions: []actions.Action{
			actions.SpawnAction{
				Count:   1,
				Factory: func(p models.Position) models.Occupier { return models.NewHerbivore(p) },
			},
			actions.SpawnAction{
				Count:   8,
				Factory: func(p models.Position) models.Occupier { return models.NewGrass(p) },
			},
			actions.SpawnAction{
				Count:   8,
				Factory: func(p models.Position) models.Occupier { return models.NewRock(p) },
			},
		},
		TurnActions: []actions.Action{
			actions.MoveAction{},
		},
		TurnCount: 1,
	}

	render.Start(&sim)
}
