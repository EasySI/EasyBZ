package main

import (
	"log"

	"github.com/EasySI/EasyBZ/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
