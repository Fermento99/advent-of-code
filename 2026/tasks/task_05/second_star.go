package task_05

import "strconv"

func FindAllPossibleOutcomes(input string, operations []MicrowaveFunc) map[string]bool {
	outcomes := map[string]bool{input: true}
	oldOutcomes := []string{input}
	operationsLength := len(operations)

	for len(oldOutcomes) > 0 {
		newOutcomes := make([]string, operationsLength*len(oldOutcomes))

		for oldOutcomeIndex, oldOutcome := range oldOutcomes {
			for operationIndex, operation := range operations {
				newOutcomes[oldOutcomeIndex*operationsLength+operationIndex] = operation(oldOutcome)
			}
		}

		oldOutcomes = []string{}

		for _, newOutcome := range newOutcomes {
			if outcomes[newOutcome] == false {
				outcomes[newOutcome] = true
				oldOutcomes = append(oldOutcomes, newOutcome)
			}
		}
	}

	return outcomes
}

func SecondStar(lines []string) string {
	operations := GetOperations(lines[0])
	outcomeMap := FindAllPossibleOutcomes("0", operations)
	return strconv.Itoa(SumOutcomes(outcomeMap))
}
