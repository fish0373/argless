package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/fish0373/argless/internal/ai"
	"github.com/fish0373/argless/internal/config"
	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/plugin"
	"github.com/fish0373/argless/internal/runner"
	"github.com/fish0373/argless/internal/settings"
	"golang.org/x/term"
)

var version = "dev"

const usage = `Argless CLI

Turn a natural language request into a shell command.

Usage: argless [OPTIONS] <REQUEST>...
       argless [OPTIONS] <PROGRAM> [REQUEST]...
       argless [OPTIONS] ask [REQUEST]...
       argless init
       argless config

Commands:
  init          Set up a provider, model, execution mode and command explanations
  config        Edit settings in an interactive menu
  ask           Skip local help lookup and let AI choose a tool

Arguments:
  <REQUEST>     Describe what you want to do in plain language
  <PROGRAM>     Use help from a program on PATH as context for the request

  With a program or ask, omit the request to enter it interactively.

Options:
      --print   Preview only. Place before the request or immediately after ask
      --        Treat the remaining words as request text
  -v, --version Show version and license information
  -h, --help    Show this help message

Examples:
  argless ask list the five largest files in this directory
  argless find files modified in the last 24 hours
  argless --print awk sum the third column of sales.tsv

Files:
  ~/.argless/config.yaml             User settings
  ~/.argless/plugins/<program>.yaml  Custom help for a local program`

var programName = regexp.MustCompile(`^[\w.+][\w.+@-]*$`)

func terminal(f *os.File) bool { return term.IsTerminal(int(f.Fd())) }

type options struct {
	request                       []string
	printOnly, ask, help, version bool
}

// Only parse Argless flags before the request. Flags following a program
// or the first word of a description belong to the user.
func parseOptions(args []string) (options, error) {
	var opts options
	for len(args) > 0 {
		arg := args[0]
		switch {
		case arg == "--print":
			opts.printOnly = true
		case arg == "-v" || arg == "--version":
			opts.version = true
			return opts, nil
		case arg == "--help" || arg == "-h":
			opts.help = true
			return opts, nil
		case arg == "--":
			opts.ask = true
			opts.request = args[1:]
			return opts, nil
		case strings.HasPrefix(arg, "-"):
			return options{}, fmt.Errorf("unknown option %q. See argless --help", arg)
		case arg == "ask" && !opts.ask:
			opts.ask = true
		default:
			opts.request = args
			return opts, nil
		}
		args = args[1:]
	}
	opts.help = !opts.ask
	return opts, nil
}

func Run(args []string) error {
	opts, err := parseOptions(args)
	if err != nil {
		return err
	}
	if opts.version {
		fmt.Println("argless version", version)
		fmt.Println("Copyright (C) 2026 RongWu (fish0373)")
		fmt.Println("License: GNU GPL version 3 only (GPL-3.0-only)")
		fmt.Println("This program comes with absolutely no warranty.")
		return nil
	}
	if opts.help {
		fmt.Println(usage)
		return nil
	}
	args = opts.request
	var tool, file string
	if !opts.ask {
		if args[0] == "init" || args[0] == "config" {
			if len(args) != 1 || opts.printOnly {
				return fmt.Errorf("usage: argless %s", args[0])
			}
			return config.Initialize(args[0])
		}
		if programName.MatchString(args[0]) {
			if path, err := exec.LookPath(args[0]); err == nil {
				tool, file = args[0], path
				args = args[1:]
			}
		}
	}
	interactive := terminal(os.Stdin) && terminal(os.Stderr)
	input := bufio.NewReader(os.Stdin)
	prompt := strings.TrimSpace(strings.Join(args, " "))
	if prompt == "" && interactive {
		fmt.Fprint(os.Stderr, "What would you like to do? ")
		line, err := input.ReadString('\n')
		if err != nil {
			return err
		}
		prompt = strings.TrimSpace(line)
	}
	if prompt == "" {
		return errors.New("provide a request")
	}
	var cfg settings.Config
	if _, err := settings.Read(settings.ConfigFile, &cfg); err != nil {
		return err
	}
	mode, err := settings.ExecutionMode(cfg.Mode)
	if err != nil {
		return err
	}
	cfg.Mode = mode
	var help string
	if file != "" {
		prompt = tool + " " + prompt
		var err error
		help, err = plugin.Help(file, tool)
		if err != nil {
			return err
		}
		if help == "" {
			fmt.Fprintln(os.Stderr, "No local help found. Sending the full request without help.")
		}
	}
	cfg.Debug.Log("tool=%q help_bytes=%d mode=%s", tool, len(help), cfg.Mode)
	plain := opts.printOnly || cfg.Mode == settings.PrintOnly || !interactive || !terminal(os.Stdout)
	cfg.Interactive = !plain
	if plain {
		cfg.ExplainCommand = false
	}
	proposal, err := ai.Generate(cfg, prompt, tool, help)
	if errors.Is(err, ai.ErrUnsure) && help != "" {
		cfg.Debug.Log("initial_response=UNSURE retry=without_local_help")
		help = ""
		proposal, err = ai.Generate(cfg, prompt, tool, help)
	}
	if err != nil {
		return err
	}
	if plain {
		fmt.Println(proposal.Command)
		cfg.Debug.Log("execution=print-only")
		return nil
	}
	runner.ShowSuggestion(proposal, cfg.CommandColor)
	modify := func(command string) (ai.Suggestion, error) {
		fmt.Fprint(os.Stderr, "Describe the change (sends current command to AI, Enter to skip): ")
		line, err := input.ReadString('\n')
		if err != nil {
			return ai.Suggestion{}, menu.ErrCancelled
		}
		change := strings.TrimSpace(line)
		if change == "" {
			return ai.Suggestion{Command: command}, nil
		}
		revised, err := ai.Modify(cfg, prompt, tool, help, command, change)
		if err == nil {
			prompt += "\nRequested change: " + change
		}
		return revised, err
	}
	suggest := func(history []ai.Failure) (string, error) { return ai.Regenerate(cfg, prompt, tool, help, history) }
	return runner.Execute(proposal, cfg, modify, menu.Select, suggest)
}
