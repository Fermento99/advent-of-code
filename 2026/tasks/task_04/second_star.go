package task_04

import "strings"

func SecondStar(lines []string) int {
	var barcodeBilder strings.Builder

	for _, line := range lines {
		barcodeBilder.WriteString(line)
	}

	return CalculateMinInstructionsLength(barcodeBilder.String())
}
