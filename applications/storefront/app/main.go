package main

import (
	"buybikeshop/applications/storefront/app/bootstrap"
	"os"
)

func main() {
	os.Exit(bootstrap.RunCLI())
}
