package main

import (
	"buybikeshop/applications/order/app/bootstrap"
	"os"
)

func main() {
	os.Exit(bootstrap.RunCLI())
}
