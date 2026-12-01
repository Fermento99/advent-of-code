package utils

import (
	"fmt"
	"os"
	"strings"
)

func GetInput(taskNumber string, isExampleInput bool) []string {
	var data []byte
	var err error
	var subfolder string 

	if isExampleInput {
		subfolder = "example"
	} else {
		subfolder = "actual"
	}

	path := fmt.Sprintf("./inputs/%v/%v.txt", subfolder, taskNumber)

	data, err = os.ReadFile(path)

	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(data), "\n")

	return lines[:len(lines)-1]
}
