package shell

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/app/ptr"
)

type Shell struct {
	prompt *string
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
		prompt: options.Prompt,
	}
}

func (shell *Shell) Display() string {
	return fmt.Sprintf("%s", *shell.prompt)
}
