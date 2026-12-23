package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	for _, task := range []string{"./task1", "./task2"} {
		cmd := exec.Command("go", "run", task)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintln(os.Stderr, task, err)
			os.Exit(1)
		}
	}
}
