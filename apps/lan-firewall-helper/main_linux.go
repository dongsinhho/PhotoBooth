//go:build linux

package main

import (
	"fmt"
	"os"

	"github.com/dongsinhho/PhotoBooth/internal/booth/delivery"
)

func main() {
	if err := delivery.RunLinuxFirewallHelper(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
