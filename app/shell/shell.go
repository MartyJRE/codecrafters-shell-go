package shell

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/ptr"
)

type Shell struct {
	prompt string
	exit   bool
	paths  []string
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

	path := os.Getenv("PATH")
	paths := strings.Split(path, ":")

	return Shell{
		prompt: *options.Prompt,
		exit:   false,
		paths:  paths,
	}
}

const (
	builtInExit = "exit"
	builtInEcho = "echo"
	builtInType = "type"
)

func (shell *Shell) handleCommand(command string) {
	commandParts := strings.Split(command, " ")
	arguments := commandParts[1:]
	switch commandParts[0] {
	// built-ins
	case builtInExit:
		{
			shell.exit = true
		}
	case builtInEcho:
		{
			fmt.Println(strings.Join(arguments, " "))
		}
	case builtInType:
		{
			subCommand := arguments[0]
			builtIns := map[string]string{
				builtInExit: builtInExit,
				builtInEcho: builtInEcho,
				builtInType: builtInType,
			}
			_, ok := builtIns[subCommand]
			if ok {
				fmt.Printf("%s is a shell builtin\n", subCommand)
			} else {
				for _, path := range shell.paths {
					stat, statErr := os.Stat(path + "/" + subCommand)
					if statErr != nil {
						//shell.unhandledError(1, statErr)
						continue
					}
					if stat.Mode()&0111 != 0 {
						fmt.Printf("%[1]s is %[2]s/%[1]s\n", subCommand, path)
						return
					}
				}
				fmt.Printf("%s: not found\n", subCommand)
			}
		}
	// not found
	default:
		{
			fmt.Printf("%s: command not found\n", command)
		}
	}
}

func (shell *Shell) Run() {
	fmt.Printf("%s", shell.prompt)
	command, commandError := bufio.NewReader(os.Stdin).ReadString('\n')
	if commandError != nil {
		shell.unhandledError(1, commandError)
	}
	shell.handleCommand(command[:len(command)-1])
}

func (shell *Shell) unhandledError(code int, err error) {
	fmt.Fprintf(os.Stderr, "Unhandled error: %s\n", err)
	os.Exit(code)
}

func (shell *Shell) ShouldExit() bool {
	return shell.exit
}
