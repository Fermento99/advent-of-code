package main

import (
	"aoc-26/utils"
	"fmt"
	"strings"
	"time"
)

func RunTests(inputs map[string][]string, tests map[string]string, function func([]string) string) {
	for testKey, testResult := range tests {
		testStart := time.Now()
		result := function(inputs[testKey])
		testElapsed := time.Since(testStart)
		testName := strings.ToUpper(testKey)

		if result == testResult {
			fmt.Printf("\033[32m✔\033[0m\tTest %v passed (result: %v)", testName, testResult)
		} else {
			fmt.Printf("\033[31m✘\033[0m\tTest %v failed (expected: %v, received: %v)", testName, testResult, result)
		}
		fmt.Printf("\t\tTime elapsed: %v\n", testElapsed)
	}
}

func Test(FirstStar, SecondStar func([]string) string) {
	tests := utils.GetTests(taskNumber)

	fmt.Println("### First Star Tests")
	RunTests(tests.Inputs, tests.FisrtStarResults, FirstStar)

	fmt.Println("\n### Second Star Tests")
	RunTests(tests.Inputs, tests.SecondStarResults, SecondStar)
}
