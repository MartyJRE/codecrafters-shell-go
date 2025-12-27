package main

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/app/shell"
)

func main() {
	sh := shell.CreateShell(nil)
	fmt.Print(sh.Display())
}
