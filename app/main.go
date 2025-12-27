package main

import (
	"github.com/codecrafters-io/shell-starter-go/app/shell"
)

func main() {
	sh := shell.CreateShell(nil)
	for !sh.ShouldExit() {
		sh.Run()
	}
}
