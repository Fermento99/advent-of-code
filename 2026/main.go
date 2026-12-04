package main

import (
	task "aoc-26/tasks/task_03"
)

var isTest bool = false
var taskNumber string = "03"

func main() {
	if (isTest) {
		Test(task.FirstStar, task.SecondStar)
	} else {
		Solve(task.FirstStar, task.SecondStar)
	}
}