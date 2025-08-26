package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/ChumbaJ/calendarapp/calendar"
	"github.com/ChumbaJ/calendarapp/logger"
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
		"addev": {
			name: "addev",
			description: "adds an event | add <name> [YYYY-MM-DD]",
			run: func(args []string) error {
				if len(args) < 2 {
					return errors.New("format: add \"event name\" \"date-time (optional)\"");
				}

				name := args[0];
				at := args[1];

				c.AddEvent(name, at)
				return nil
			},
		},
		"rmev": {
			name: "rmev",
			description: "removes an event | rmev <name>",
			run: func(args []string) error { 
				if len(args) != 1 {
					return errors.New("enter an event name")
				}

				name := args[0];
				
				c.RemoveEvent(name)
				return nil
			},
		},
		"renev": {
			name: "renev",
			description: "renames an event | update <old-name> <new-name>",
			run: func(args []string) error {
				if len(args) != 2 {
					return errors.New("enter name and a new name");
					
				}
		
				name := args[0];
				newName := args[1];

				c.RenameEvent(name, newName)
				return nil 
			},
		},
		"list": {
			name: "list",
			description: "outputs all events",
			run: func(args []string) error { c.List(); return nil },
		},
		"exit": {
			name: "exit",
			description: "exits cli",
			run: func(args []string) error { return nil },
		},
		"setrem": {
			name: "setrem",
			description: "sets an event reminder | setrem <event-name> \"message\" <delay in s,m,h,d> (10s, 1m, ...)",
			run: func(args []string) error { 
				if len(args) != 3 {
					return errors.New("uou must specify \"event-name\" \"message\" \"time\"")
				}

				name := args[0];
				msg := args[1];
				after := args[2];

				c.SetEventReminder(name, msg, after);
				return nil 
			},
		},
		"rmrem": {
			name: "rmrem",
			description: "removes an event reminder | rmrem <event-name>",
			run: func(args []string) error {
				if len(args) != 1 {
					fmt.Println("You must specify an <event-name>")
				}
		
				name := args[0];

				c.RemoveEventReminder(name)
				return nil 
			},
		},
		"clear": {
			name: "clear",
			description: "clears the console",
			run: func(args []string) error { Clear(); return nil },
		},
		"help": {
			name: "help",
			description: "outputs help",
			run: func(args []string) error { c.Help(); return nil },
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
		fmt.Print(err)
		return
	}
}

func (cli *Cli) completer(d prompt.Document) []prompt.Suggest {
	suggestions := make([]prompt.Suggest, 0, len(cli.commands));

	for _, c := range cli.commands {
		suggestions = append(suggestions, prompt.Suggest{
			Text: c.name,
			Description: c.description,
		})
	}

	return prompt.FilterHasPrefix(suggestions, d.GetWordBeforeCursor(), true)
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