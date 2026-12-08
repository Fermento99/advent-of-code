package task_05

import (
	"strconv"
	"strings"
)

func GetOperations(operationList string) []MicrowaveFunc {
	operationSignatures := strings.Split(operationList, " ")
	operationFunctions := make([]MicrowaveFunc, len(operationSignatures))

	for index, operation := range operationSignatures {
		if operation == "[bksp]" {
			operationFunctions[index] = Bksp
		} else if operation == "[oct]" {
			operationFunctions[index] = SafetyWrapper(Oct)
		} else if strings.HasPrefix(operation, "[/") {
			operationFunctions[index] = GetSlash(operation[2:3])
		} else if strings.HasPrefix(operation, "[*") {
			operationFunctions[index] = SafetyWrapper(GetStar(operation[2:3]))
		} else if strings.Contains(operation, "->") {
			operationFunctions[index] = GetArrow(operation[1:2], operation[4:5])
		} else {
			operationFunctions[index] = SafetyWrapper(GetNumber(operation[1:2]))
		}
	}

	return operationFunctions
}

func SumOutcomes(outcomes map[string]bool) int {
	sum := 0

	for outcome := range outcomes {
		value, err := strconv.Atoi(outcome)

		if err != nil {
			panic(err)
		}

		sum += value
	}

	return sum
}
