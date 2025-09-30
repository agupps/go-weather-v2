package main

import (
	"go-weather/internal/app"
	"os"
)

func main() {
	os.Exit(app.New().Run())
}
