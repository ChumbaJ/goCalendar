package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/ChumbaJ/goCalendar/calendar"
	"github.com/ChumbaJ/goCalendar/logger"
	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"
)


type command struct {
	name string
	description string
	run func(args []string) error
}

type Cli struct {
	calendar *calendar.Calendar;
	commands map[string]*command;
}

func New(c *calendar.Calendar) *Cli {
	commands := map[string]*command{
		"add": {
			name: "add",
			description: "add <name> <YYYY-MM-DD or date/time>",
			run: func(args []string) error {
				if len(args) < 2 {
					return errors.New("format: add \"event name\" \"date-time (optional)\"");
				}

				name := args[0];
				at := args[1];

				return c.AddEvent(name, at)
			},
		},
		"rm": {
			name: "rm",
			description: "rm <name>",
			run: func(args []string) error { 
				if len(args) != 1 {
					return errors.New("enter an event name")
				}

				name := args[0];
				
				return c.RemoveEvent(name)
			},
		},
		"rename": {
			name: "rename",
			description: "rename <old-name> <new-name>",
			run: func(args []string) error {
				if len(args) != 2 {
					return errors.New("enter name and a new name");
					
				}
		
				name := args[0];
				newName := args[1];

				return c.RenameEvent(name, newName)
			},
		},
		"list": {
			name: "list",
			description: "list all events",
			run: func(args []string) error { return c.List() },
		},
		"exit": {
			name: "exit",
			description: "exit CLI",
			run: func(args []string) error { return nil },
		},
		"setrem": {
			name: "setrem",
			description: "setrem <event-name> <message> <delay: 10s|1m|1h|1d>",
			run: func(args []string) error { 
				if len(args) != 3 {
					return errors.New("you must specify \"event-name\" \"message\" \"time\"")
				}

				name := args[0];
				msg := args[1];
				after := args[2];

				return c.SetEventReminder(name, msg, after)
			},
		},
		"rmrem": {
			name: "rmrem",
			description: "rmrem <event-name>",
			run: func(args []string) error {
				if len(args) != 1 {
					return errors.New("you must specify an <event-name>")
				}
		
				name := args[0];

				return c.RemoveEventReminder(name)
			},
		},
		"clear": {
			name: "clear",
			description: "clear the console",
			run: func(args []string) error { Clear(); return nil },
		},
		"help": {
			name: "help",
			description: "show this help",
			run: func(args []string) error { printHelp(); return nil },
		},
	}
	
	return &Cli{
		calendar: c,
		commands: commands,
	}
}

func (cli *Cli) executor(input string) {
	parts, err := shlex.Split(input);
	if err != nil {
		fmt.Println(err)
		return;
	}

	command := strings.ToLower(parts[0])
	args := parts[1:];
	
	log := command + " " + strings.Join(args, " ");
	logger.Info(log);

	if _, ok := cli.commands[command]; !ok {
		fmt.Println("No such command")
		return
	};

	err = cli.commands[command].run(args)
	if err != nil {
		logger.Error(fmt.Sprintf("cmd=%s args=%q err=%v", command, args, err))
		fmt.Println(err)
		return
	}

	// Contextual success messages
	switch command {
	case "add":
		fmt.Println("Event added.")
	case "rm":
		fmt.Println("Event removed.")
	case "rename":
		fmt.Println("Event renamed.")
	case "setrem":
		fmt.Println("Reminder set.")
	case "rmrem":
		fmt.Println("Reminder removed.")
	}
}

func (cli *Cli) completer(d prompt.Document) []prompt.Suggest {
	text := d.TextBeforeCursor()
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return cli.commandSuggestions(d.GetWordBeforeCursor())
	}

	cmdName := strings.ToLower(parts[0])
	cmd, ok := cli.commands[cmdName]
	if !ok {
		return cli.commandSuggestions(d.GetWordBeforeCursor())
	}

	return prompt.FilterHasPrefix([]prompt.Suggest{{Text: cmd.name, Description: cmd.description}}, d.GetWordBeforeCursor(), true)
}

func (cli *Cli) commandSuggestions(prefix string) []prompt.Suggest {
	suggestions := make([]prompt.Suggest, 0, len(cli.commands))
	for _, c := range cli.commands {
		suggestions = append(suggestions, prompt.Suggest{Text: c.name, Description: c.description})
	}
	return prompt.FilterHasPrefix(suggestions, prefix, true)
}

func (cli *Cli) Run() {
	p := prompt.New(
		cli.executor,
		cli.completer,
		prompt.OptionPrefix("> "),
		prompt.OptionSetExitCheckerOnInput(func(in string, breakline bool) bool {
			s := strings.TrimSpace(in);
			return s == "exit" && breakline;
		}),
	)

	p.Run();
}

func printHelp() {
	fmt.Println("\nCalendar CLI")
	fmt.Println("Usage:")
	fmt.Println("  add <name> <date>")
	fmt.Println("  rm <name>")
	fmt.Println("  rename <old-name> <new-name>")
	fmt.Println("  list")
	fmt.Println("  setrem <event-name> <message> <delay>")
	fmt.Println("  rmrem <event-name>")
	fmt.Println("  clear | help | exit")
	fmt.Println("")
	fmt.Println("Commands:")
	// aligned output
	fmt.Printf("  %-10s %s\n", "add", "add <name> <YYYY-MM-DD or date/time>")
	fmt.Printf("  %-10s %s\n", "rm", "rm <name>")
	fmt.Printf("  %-10s %s\n", "rename", "rename <old-name> <new-name>")
	fmt.Printf("  %-10s %s\n", "list", "list all events")
	fmt.Printf("  %-10s %s\n", "setrem", "setrem <event-name> <message> <delay: 10s|1m|1h|1d>")
	fmt.Printf("  %-10s %s\n", "rmrem", "rmrem <event-name>")
	fmt.Printf("  %-10s %s\n", "clear", "clear the console")
	fmt.Printf("  %-10s %s\n", "help", "show this help")
	fmt.Printf("  %-10s %s\n", "exit", "exit CLI")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("  add \"Meeting\" 2025-01-01")
	fmt.Println("  setrem \"Meeting\" \"Prepare slides\" 30m")
}

func Clear() {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	default:
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}