package entities

import "fmt"

type Planet struct {
	Name   string
	Radius int
}

func (p Planet) Display() string {
	return fmt.Sprintf("Planet: %s (Radius %dkm)", p.Name, p.Radius)
}
