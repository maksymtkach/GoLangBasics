package main

import (
	"fmt"
	"io/ioutil"
	"math/rand"
	"os"
	"strings"
	"time"
)

// Функція перевіряє слово на подвоєні літери
// і замінює їх на "+"
func replaceDoubleLetters(word string) string {
	runes := []rune(word)
	var result []rune

	for i := 0; i < len(runes); i++ {
		if i < len(runes)-1 && runes[i] == runes[i+1] {
			result = append(result, '+')
			i++ // пропускаємо наступний символ, бо вже замінено
		} else {
			result = append(result, runes[i])
		}
	}
	return string(result)
}

// Перемішування літер у слові
func shuffleWord(word string) string {
	runes := []rune(word)
	rand.Shuffle(len(runes), func(i, j int) {
		runes[i], runes[j] = runes[j], runes[i]
	})
	return string(runes)
}

func main() {
	// 1. Зчитування файлу
	inputData, err := ioutil.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Помилка читання файлу:", err)
		os.Exit(1)
	}

	// 2. Розбиваємо на рядки
	lines := strings.Split(string(inputData), "\n")

	var outputLines []string
	rand.Seed(time.Now().UnixNano())

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		// 3. Розділення на слова по пробілу та комі
		words := strings.FieldsFunc(line, func(r rune) bool {
			return r == ' ' || r == ','
		})

		// 4. Обробка кожного слова
		for i, w := range words {
			w = replaceDoubleLetters(w) // заміна подвоєнь
			w = shuffleWord(w)          // перемішування
			words[i] = w
		}

		// 5. З’єднання слів у рядок через "-"
		newLine := strings.Join(words, "-")
		outputLines = append(outputLines, newLine)
	}

	// 6. Запис у новий файл
	err = ioutil.WriteFile("output.txt", []byte(strings.Join(outputLines, "\n")), 0644)
	if err != nil {
		fmt.Println("Помилка запису файлу:", err)
		os.Exit(1)
	}

	fmt.Println("Готово! Результат у output.txt")
}
