package main

import (
	"fmt"
	"os"

	_ "github.com/joho/godotenv/autoload"

	"todo-api/internal/wire"
)

func main() {

	if err := wire.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}

}
