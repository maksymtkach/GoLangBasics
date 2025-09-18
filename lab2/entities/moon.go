package entities

import "fmt"

type Moon struct {
	Name   string
	Planet Planet
}

func (m Moon) Display() string {
	return fmt.Sprintf("Moon: %s (orbits %s)", m.Name, m.Planet.Name)
}
