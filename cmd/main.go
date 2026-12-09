package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"example.com/m/v2/internal/app"
	"example.com/m/v2/internal/git"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	count, err := app.Run(dir)
	if errors.Is(err, git.ErrNoRepository) {
		fmt.Println("No repository found")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	if count > 0 {
		fmt.Printf("Amended %d commit(s).\n", count)
	}
}
