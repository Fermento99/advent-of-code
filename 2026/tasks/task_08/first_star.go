package task_08

import (
	"strconv"
	"strings"
)

func GetParameters(lines []string) (string, int, int) {
	seed, _ := strings.CutPrefix(lines[0], "Seed: ")
	start, _ := strings.CutPrefix(lines[1], "Password start: ")
	length, _ := strings.CutPrefix(lines[2], "Password length: ")

	startIndex, _ := strconv.Atoi(start)
	passwordLength, _ := strconv.Atoi(length)

	return seed, startIndex, passwordLength
}

func GeneratePassword(seed string, startIndex, passwordLength int) string {
	endIndex := startIndex + passwordLength - 1
	password := seed

	var i int

	for i = 0; len(password)+i < endIndex; i++ {
		suffix := password[0 : 2*i+1]
		reverseSuffixBuilder := strings.Builder{}

		for j := i; j >= 0; j-- {
			reverseSuffixBuilder.WriteByte(suffix[j])
		}

		password = password[1:] + reverseSuffixBuilder.String()
	}

	return password[startIndex-1-i : endIndex-i]
}

func FirstStar(lines []string) string {
	seed, startIndex, passwordLength := GetParameters(lines)
	return GeneratePassword(seed, startIndex, passwordLength)
}
