package task_08

func SecondStar(lines []string) string {
	seed, startIndex, passwordLength := GetParameters(lines)
	return GeneratePassword(seed, startIndex+100000000000000, passwordLength)
}
