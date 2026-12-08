package utils

import (
	"fmt"
	"os"
	"strings"
)

func ReadFile(path string) []string {
	data, err := os.ReadFile(path)

	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(data), "\n")

	return lines[:len(lines)-1]
}

func ReadFiles(path string, prefix string) map[string][]string {
	fileMap := make(map[string][]string)
	files, err := os.ReadDir(path)

	if err != nil {
		panic(err)
	}

	for _, file := range files {
		name := file.Name()
		content := ReadFile(path + name)
		name, _ = strings.CutPrefix(name, prefix)
		name, _ = strings.CutSuffix(name, ".txt")
		fileMap[name] = content
	}

	return fileMap
}

func ReadInputs(path string) map[string][]string {
	return ReadFiles(path, "input_")
}

func ReadResults(path string) map[string]string {
	files := ReadFiles(path, "result_")
	results := make(map[string]string)

	for name, content := range files {
		results[name] = content[0]
	}

	return results
}

func GetPersonalInput(taskNumber string) []string {
	path := fmt.Sprintf("./inputs/actual/%v.txt", taskNumber)

	return ReadFile(path)
}

type TestSuite struct {
	Inputs            map[string][]string
	FisrtStarResults  map[string]string
	SecondStarResults map[string]string
}

func GetTests(taskNumber string) TestSuite {
	pathPrefix := fmt.Sprintf("./inputs/example/%v", taskNumber)

	inputsPath := fmt.Sprintf("%v/inputs/", pathPrefix)
	firstStarResultsPath := fmt.Sprintf("%v/results_first_star/", pathPrefix)
	secondStarResultsPath := fmt.Sprintf("%v/results_second_star/", pathPrefix)

	testInputs := ReadInputs(inputsPath)
	fisrtStarResults := ReadResults(firstStarResultsPath)
	secondStarResults := ReadResults(secondStarResultsPath)

	return TestSuite{
		Inputs:            testInputs,
		FisrtStarResults:  fisrtStarResults,
		SecondStarResults: secondStarResults,
	}
}
