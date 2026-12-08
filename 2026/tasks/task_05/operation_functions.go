package task_05

import (
	"strconv"
	"strings"
)

type MicrowaveFunc = func(string) string

func GetNumber(a string) MicrowaveFunc {
	return func(input string) string {
		if input == "0" {
			return a
		}
		return input + a
	}
}

func GetStar(a string) MicrowaveFunc {
	starValue, err := strconv.Atoi(a)

	if err != nil {
		panic(err)
	}

	return func(input string) string {
		currentValue, err := strconv.Atoi(input)

		if err != nil {
			panic(err)
		}

		return strconv.Itoa(currentValue * starValue)
	}
}

func GetSlash(a string) MicrowaveFunc {
	slashValue, err := strconv.Atoi(a)

	if err != nil {
		panic(err)
	}

	return func(input string) string {
		currentValue, err := strconv.Atoi(input)

		if err != nil {
			panic(err)
		}

		return strconv.Itoa(currentValue / slashValue)
	}
}

func GetArrow(a, b string) MicrowaveFunc {
	return func(input string) string {
		return strings.Join(strings.Split(input, a), b)
	}
}

func Oct(input string) string {
	currentValue, err := strconv.Atoi(input)

	if err != nil {
		panic(err)
	}

	return strconv.FormatInt(int64(currentValue), 8)
}

func Bksp(input string) string {
	inputLength := len(input)
	if inputLength == 1 {
		return "0"
	}

	return input[:inputLength-1]
}

func SafetyWrapper(f MicrowaveFunc) MicrowaveFunc {
	return func(input string) string {
		output := f(input)

		if len(output) > 4 {
			return input
		}

		return output
	}
}
