package entities

import "fmt"

type Star struct {
	Name   string
	Mass   float64
	System string
}

func (s Star) Display() string {
	return fmt.Sprintf("Star: %s (Mass %.2f, System: %s)", s.Name, s.Mass, s.System)
}
