package day2

import (
	"fmt"
	"os"

	"github.com/muresan-gabriel/aoc-2026/utils"
)

func Day2() {
	input, err := os.ReadFile("./day2/day2_input")
	utils.Check(err)
	robotProgram := string(input)

	fmt.Println(robotProgram)

}
