package task_04

import "strconv"

func GetPersistedColors(line string) map[rune][]int {
	persistedColors := make(map[rune][]int)

	for index, character := range line {
		if character != '?' {
			persistedColors[character] = append(persistedColors[character], index)
		}
	}

	return persistedColors
}

func IsRecreateBarcodePossible(persistedColors map[rune][]int, length int) bool {
	template := make([]rune, length)

	for color, positions := range persistedColors {
		for _, position := range positions {
			templatePosition := position % length
			if template[templatePosition] == 0 {
				template[templatePosition] = color
			} else if template[templatePosition] != color {
				return false
			}
		}
	}

	return true
}

func CalculateMinInstructionsLength(line string) int {
	persistedColors := GetPersistedColors(line)

	minLength := len(persistedColors)

	if minLength < 2 {
		return 1
	}

	for !IsRecreateBarcodePossible(persistedColors, minLength) {
		minLength++
	}

	return minLength
}

func FirstStar(lines []string) string {
	sum := 0

	for _, line := range lines {
		sum += CalculateMinInstructionsLength(line)
	}

	return strconv.Itoa(sum)
}
