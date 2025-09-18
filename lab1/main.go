package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var r = bufio.NewReader(os.Stdin)

func readLine(prompt string) (string, error) {
	fmt.Print(prompt)
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func readNonEmptyLine(prompt string) string {
	for {
		s, _ := readLine(prompt)
		if s != "" {
			return s
		}
		fmt.Println("Порожній ввід. Спробуйте ще раз.")
	}
}

func readInt(prompt string) (int, error) {
	s, err := readLine(prompt)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("очікувалося ціле число")
	}
	return n, nil
}

func normKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func main() {
	students := make(map[string][]int)
	for {
		fmt.Println("\nМеню:")
		fmt.Println("1) Створити студента")
		fmt.Println("2) Додати оцінку студенту")
		fmt.Println("3) Показати оцінки студента")
		fmt.Println("4) Показати середню оцінку")
		fmt.Println("5) Вийти")

		choice, err := readInt("Ваш вибір: ")
		if err != nil {
			fmt.Println("Помилка:", err)
			continue
		}

		switch choice {
		case 1:
			createStudent(students)
		case 2:
			addGrade(students)
		case 3:
			showStudent(students)
		case 4:
			showAvg(students)
		case 5:
			fmt.Println("Вихід.")
			return
		default:
			fmt.Println("Невірний пункт меню.")
		}
	}
}

func createStudent(students map[string][]int) {
	name := readNonEmptyLine("Ім'я студента: ")
	key := normKey(name)
	if _, ok := students[key]; ok {
		fmt.Println("Такий студент уже існує.")
		return
	}
	students[key] = []int{}
	fmt.Println("Студента створено.")
}

func addGrade(students map[string][]int) {
	name := readNonEmptyLine("Ім'я студента: ")
	key := normKey(name)
	grades, ok := students[key]
	if !ok {
		fmt.Println("Студента не знайдено.")
		return
	}

	g, err := readInt("Оцінка (0–100): ")
	if err != nil || g < 0 || g > 100 {
		fmt.Println("Некоректна оцінка.")
		return
	}

	grades = append(grades, g)
	students[key] = grades
	fmt.Println("Оцінку додано.")
}

func showStudent(students map[string][]int) {
	name := readNonEmptyLine("Ім'я студента: ")
	key := normKey(name)
	if grades, ok := students[key]; ok {
		fmt.Printf("%s: %v\n", name, grades)
	} else {
		fmt.Println("Студента не знайдено.")
	}
}

func showAvg(students map[string][]int) {
	name := readNonEmptyLine("Ім'я студента: ")
	key := normKey(name)
	grades, ok := students[key]
	if !ok {
		fmt.Println("Студента не знайдено.")
		return
	}
	if len(grades) == 0 {
		fmt.Println("Немає оцінок.")
		return
	}

	sum := 0
	for _, g := range grades {
		sum += g
	}
	avg := float64(sum) / float64(len(grades))
	fmt.Printf("Середня оцінка %s: %.2f\n", name, avg)
}
