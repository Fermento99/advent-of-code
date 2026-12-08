package task_04

import (
	"strconv"
	"strings"
)

func SecondStar(lines []string) string {
	var barcodeBilder strings.Builder

	for _, line := range lines {
		barcodeBilder.WriteString(line)
	}

	return strconv.Itoa(CalculateMinInstructionsLength(barcodeBilder.String()))
}
