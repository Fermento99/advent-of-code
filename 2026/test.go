package main

import (
	"aoc-26/utils"
	"fmt"
	"strings"
)

func RunTests(inputs map[string] []string, tests map[string] int, function func ([]string) int) {
	for testKey, testResult := range tests {
		result := function(inputs[testKey])
		testName := strings.ToUpper(testKey)

		if (result == testResult) {
			fmt.Printf("\033[32m✔\033[0m\tTest %v passed (result: %v)\n", testName, testResult)
		} else {
			fmt.Printf("\033[31m✘\033[0m\tTest %v failed (expected: %v, received: %v)\n", testName, testResult, result)
		}
	}
}

func Test(FirstStar, SecondStar func ([]string) int) {
	tests := utils.GetTests(taskNumber)
	
	fmt.Println("### First Star Tests")
	RunTests(tests.Inputs, tests.FisrtStarResults, FirstStar)


	fmt.Println("\n### Second Star Tests")
	RunTests(tests.Inputs, tests.SecondStarResults, SecondStar)
}