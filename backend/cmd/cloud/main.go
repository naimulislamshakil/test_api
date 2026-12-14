package main

import (
	"fmt"
	"os"

	"example.invalid/api-testing-platform/backend/internal/shared/buildinfo"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(buildinfo.String())
		return
	}
	fmt.Println("api-testing-platform cloud backend (foundation)")
}
