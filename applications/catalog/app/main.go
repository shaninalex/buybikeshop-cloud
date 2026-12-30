package main

import (
	"buybikeshop/applications/catalog/app/bootstrap"
	"os"
)

func main() {
	os.Exit(bootstrap.RunCLI())
}
