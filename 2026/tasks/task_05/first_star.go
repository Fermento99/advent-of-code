package task_05

import (
	"strconv"
)

func FindPossibleOutcomes(input string, operations []MicrowaveFunc, depth int) map[string]bool {
	outcomes := map[string]bool{input: true}
	oldOutcomes := []string{input}
	operationsLength := len(operations)

	for range depth {
		newOutcomes := make([]string, operationsLength*len(oldOutcomes))

		for oldOutcomeIndex, oldOutcome := range oldOutcomes {
			for operationIndex, operation := range operations {
				newOutcomes[oldOutcomeIndex*operationsLength+operationIndex] = operation(oldOutcome)
			}
		}

		for _, newOutcome := range newOutcomes {
			outcomes[newOutcome] = true
		}

		oldOutcomes = newOutcomes
	}

	return outcomes
}

func FirstStar(lines []string) string {
	operations := GetOperations(lines[0])
	outcomeMap := FindPossibleOutcomes("0", operations, 3)
	return strconv.Itoa(SumOutcomes(outcomeMap))
}
