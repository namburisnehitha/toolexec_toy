package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {

	if len(os.Args) > 1 && os.Args[2] != "-V=full" {
		fmt.Println("intercepted:", os.Args)
	}

	cmd := exec.Command(os.Args[1], os.Args[2:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		os.Exit(1)
	}

}
