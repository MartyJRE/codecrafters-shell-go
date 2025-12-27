package shell

import (
	"bufio"
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/app/ptr"
)

type Shell struct {
	prompt string
	exit   bool
}

type Options struct {
	Prompt *string
}

func CreateShell(options *Options) Shell {
	defaultOptions := Options{
		Prompt: ptr.String("$ "),
	}

	if options == nil {
		return CreateShell(&defaultOptions)
	}

	if options.Prompt == nil {
		options.Prompt = defaultOptions.Prompt
	}

	return Shell{
		prompt: *options.Prompt,
		exit:   false,
	}
}

func (shell *Shell) HandleCommand(command string) {
	switch command {
	// built-ins
	case "exit":
		{
			shell.exit = true
			return
		}
	// not found
	default:
		{
			fmt.Printf("%s: command not found\n", command)
			return
		}
	}
}

func (shell *Shell) Run() {
	fmt.Printf("%s", shell.prompt)
	command, commandError := bufio.NewReader(os.Stdin).ReadString('\n')
	if commandError != nil {
		shell.UnhandledError(1, commandError)
	}
	shell.HandleCommand(command[:len(command)-1])
}

func (shell *Shell) UnhandledError(code int, err error) {
	fmt.Fprintf(os.Stderr, "Unhandled error: %s\n", err)
	os.Exit(code)
}

func (shell *Shell) ShouldExit() bool {
	return shell.exit
}
