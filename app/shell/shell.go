package shell

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/ptr"
)

type Shell struct {
	prompt      string
	exit        bool
	cwd         string
	home        string
	paths       []string
	historyPath string
}

type Options struct {
	Prompt      *string
	HistoryPath *string
}

func CreateShell(options *Options) Shell {
	file, _ := os.CreateTemp(".", "history")
	defaultOptions := Options{
		Prompt:      ptr.String("$ "),
		HistoryPath: ptr.String(file.Name()),
	}

	if options == nil {
		return CreateShell(&defaultOptions)
	}

	if options.Prompt == nil {
		options.Prompt = defaultOptions.Prompt
	}
	if options.HistoryPath == nil {
		options.HistoryPath = defaultOptions.HistoryPath
	}

	path := os.Getenv("PATH")
	paths := strings.Split(path, ":")

	cwd, cwdErr := os.Getwd()
	if cwdErr != nil {
		log.Fatalf("Failed to get current working directory: %s", cwdErr)
	}

	return Shell{
		prompt:      *options.Prompt,
		historyPath: *options.HistoryPath,
		exit:        false,
		paths:       paths,
		home:        os.Getenv("HOME"),
		cwd:         cwd,
	}
}

const (
	builtInExit    = "exit"
	builtInEcho    = "echo"
	builtInType    = "type"
	builtInPwd     = "pwd"
	builtInCd      = "cd"
	builtInHistory = "history"
)

func (shell *Shell) findExecutable(executable string) (string, error) {
	for _, path := range append(shell.paths, shell.cwd) {
		stat, statErr := os.Stat(path + "/" + executable)
		if statErr != nil {
			continue
		}
		if stat.Mode()&0111 != 0 {
			return fmt.Sprintf("%s/%s", path, executable), nil
		}
	}
	return "", fmt.Errorf("%s is not executable", executable)
}

func (shell *Shell) parseArguments(command string) (string, []string) {
	var args []string
	var currentArg strings.Builder
	inQuotes := false
	quoteChar := byte(0)

	for i := 0; i < len(command); i++ {
		char := command[i]

		if (char == '\'' || char == '"') && !inQuotes {
			inQuotes = true
			quoteChar = char
		} else if char == quoteChar && inQuotes {
			inQuotes = false
			quoteChar = 0
		} else if char == ' ' && !inQuotes {
			if currentArg.Len() > 0 {
				args = append(args, currentArg.String())
				currentArg.Reset()
			}
		} else {
			currentArg.WriteByte(char)
		}
	}

	if currentArg.Len() > 0 {
		args = append(args, currentArg.String())
	}

	if len(args) == 0 {
		return "", []string{}
	}

	return args[0], args[1:]
}

func (shell *Shell) writeHistory(command string) {
	file, fileErr := os.OpenFile(shell.historyPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if fileErr != nil {
		shell.unhandledError(1, fileErr)
	}
	defer file.Close()
	file.WriteString(command + "\n")
}

func (shell *Shell) printHistory(lastLines *int) {
	file, fileErr := os.Open(shell.historyPath)
	if fileErr != nil {
		shell.unhandledError(1, fileErr)
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	lines := make([]string, 0)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		line = line[:len(line)-1]
		lines = append(lines, line)
	}
	for idx, line := range lines {
		if lastLines != nil && idx < len(lines)-*lastLines {
			continue
		}
		fmt.Printf("\t%d\t%s\n", idx+1, line)
	}
}

func (shell *Shell) handleCommand(command string) {
	shell.writeHistory(command)
	realCommand, arguments := shell.parseArguments(command)
	switch realCommand {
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
				builtInExit:    builtInExit,
				builtInEcho:    builtInEcho,
				builtInType:    builtInType,
				builtInPwd:     builtInPwd,
				builtInCd:      builtInCd,
				builtInHistory: builtInHistory,
			}
			_, ok := builtIns[subCommand]
			if ok {
				fmt.Printf("%s is a shell builtin\n", subCommand)
			} else {
				executableSubCommand, executableSubCommandErr := shell.findExecutable(subCommand)
				if executableSubCommandErr == nil {
					fmt.Printf("%s is %s\n", subCommand, executableSubCommand)
					return
				}
				fmt.Printf("%s: not found\n", subCommand)
			}
		}
	case builtInPwd:
		{
			fmt.Println(shell.cwd)
		}
	case builtInCd:
		{
			if arguments[0] == "~" {
				arguments[0] = shell.home
			}
			_, statErr := os.Stat(arguments[0])
			if statErr != nil /* || !stat.IsDir()*/ {
				fmt.Printf("cd: %s: No such file or directory\n", arguments[0])
				return
			}
			if err := os.Chdir(arguments[0]); err != nil {
				shell.unhandledError(1, err)
			}
			cwd, cwdErr := os.Getwd()
			if cwdErr != nil {
				shell.unhandledError(1, cwdErr)
			}
			shell.cwd = cwd
		}
	case builtInHistory:
		{
			var lastLines *int
			if len(arguments) > 0 {
				i, err := strconv.Atoi(arguments[0])
				if err != nil {
					shell.unhandledError(1, err)
				}
				lastLines = ptr.Int(i)
			}
			shell.printHistory(lastLines)
		}
	// not found
	default:
		{
			executable, executableErr := shell.findExecutable(realCommand)
			if executableErr == nil {
				cmd := exec.Command(executable)
				cmd.Args = append([]string{realCommand}, arguments...)
				cmd.Stdin = os.Stdin
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				execErr := cmd.Run()
				if execErr != nil {
					shell.unhandledError(1, execErr)
				}
				return
			}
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
