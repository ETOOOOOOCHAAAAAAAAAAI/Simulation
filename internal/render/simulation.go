package render

import (
	"Simulation/internal/actions"
	"Simulation/internal/models"
	"fmt"
	"time"
)

type Simulation struct {
	Map         *models.WorldMap
	InitActions []actions.Action
	TurnActions []actions.Action
	TurnCount   int
}

func Start(s *Simulation) {
	for _, action := range s.InitActions {
		action.Perform(s.Map)
	}
	renderer := Renderer{}
	for {
		fmt.Print("\033[H\033[2J")
		fmt.Printf("=== ХОД %d ===\n", s.TurnCount)
		renderer.RenderMap(s.Map)
		for _, action := range s.TurnActions {
			action.Perform(s.Map)
		}
		s.TurnCount++
		time.Sleep(1 * time.Second)
	}
}
