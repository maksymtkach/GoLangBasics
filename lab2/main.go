package main

import (
	"fmt"
	"lab2/entities"
	"lab2/stream"
)

func main() {
	earth := entities.Planet{"Earth", 6371}
	mars := entities.Planet{"Mars", 3389}
	jupiter := entities.Planet{"Jupiter", 69911}

	moons := []entities.Moon{
		{"Moon", earth},
		{"Phobos", mars},
		{"Deimos", mars},
	}

	stars := []entities.Star{
		{"Sun", 1.0, "Solar"},
		{"Sirius", 2.1, "Canis Major"},
		{"Betelgeuse", 20.0, "Orion"},
	}

	// Moons of Mars
	fmt.Println("=== Moons of Mars ===")
	stream.NewStream(moons).
		Distinct().
		Filter(func(m entities.Moon) bool { return m.Planet.Name == "Mars" }).
		ForEach(func(m entities.Moon) { fmt.Println(m.Display()) })

	// Biggest planet
	fmt.Println("\n=== Biggest Planet ===")
	maxPlanet := stream.NewStream([]entities.Planet{earth, mars, jupiter}).Max(
		func(p1, p2 entities.Planet) bool { return p1.Radius > p2.Radius })
	if maxPlanet != nil {
		fmt.Println("Largest:", maxPlanet.Display())
	}

	// Stars with doubled mass
	fmt.Println("\n=== Stars with doubled mass ===")
	stream.NewStream(stars).
		Map(func(s entities.Star) entities.Star {
			s.Mass *= 2
			return s
		}).
		ForEach(func(s entities.Star) { fmt.Println(s.Display()) })
}
