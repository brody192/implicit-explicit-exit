package main

import (
	"fmt"
	"os"
	"slices"
	"time"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Println("no arguments provided")
		os.Exit(0)
	}

	switch os.Args[1] {
	case "start":
		fmt.Println("starting task...")
		time.Sleep(10 * time.Second)
		fmt.Println("task completed")
	case "migrate":
		fmt.Println("migrating...")
		time.Sleep(10 * time.Second)
		fmt.Println("migrations completed")
	}

	if slices.Contains(os.Args, "explicit-exit") {
		fmt.Println("exiting...")
		os.Exit(0)
	}
}
