//go:build !js

package desktopcli

import (
	"flag"
	"fmt"
	"strings"

	"github.com/fatih/color"
)

var (
	styleHeading = color.New(color.Bold, color.FgCyan)
	styleCommand = color.New(color.Bold, color.FgCyan)
	styleHint    = color.New(color.Faint)
	styleInfo    = color.New(color.FgCyan)
	styleSuccess = color.New(color.Bold, color.FgGreen)
	styleNotice  = color.New(color.FgYellow)
	styleWarning = color.New(color.Bold, color.FgYellow)
	styleError   = color.New(color.Bold, color.FgRed)
)

const commandColumnWidth = 11

func printUsage() {
	out := color.Output
	fmt.Fprintf(out, "%s %s %s\n\n", styleHeading.Sprint("Usage:"), styleCommand.Sprint("linear"), "<command> [options]")
	styleHeading.Fprintln(out, "Commands:")
	for _, command := range cliCommands {
		padding := max(commandColumnWidth-len(command.name), 1)
		fmt.Fprintf(out, "  %s%s%s\n", styleCommand.Sprint(command.name), strings.Repeat(" ", padding), command.description)
	}
	fmt.Fprintln(out)
	fmt.Fprintf(out, "%s %s %s\n", styleHint.Sprint("Run"), styleCommand.Sprint("linear <command> -h"), styleHint.Sprint("for command options."))
}

func newCommandFlags(command string) *flag.FlagSet {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(color.Error)
	synopsis := "[options]"
	switch command {
	case "init":
		synopsis = "[options] [directory]"
	case "serve":
		synopsis = "[options] <wasm-package>"
	}
	flags.Usage = func() {
		out := flags.Output()
		fmt.Fprintf(out, "%s %s %s\n\n", styleHeading.Sprint("Usage:"), styleCommand.Sprint("linear "+command), synopsis)
		styleHeading.Fprintln(out, "Options:")
		flags.PrintDefaults()
	}
	return flags
}

func printInfo(format string, args ...any) {
	styleInfo.Fprintf(color.Output, format+"\n", args...)
}

func printSuccess(format string, args ...any) {
	styleSuccess.Fprintf(color.Output, format+"\n", args...)
}

func printNotice(format string, args ...any) {
	styleNotice.Fprintf(color.Output, format+"\n", args...)
}

func printHint(format string, args ...any) {
	styleHint.Fprintf(color.Output, format+"\n", args...)
}

func printWarning(format string, args ...any) {
	styleWarning.Fprintf(color.Error, format+"\n", args...)
}

func printError(format string, args ...any) {
	styleError.Fprintf(color.Error, format+"\n", args...)
}

// PrintError reports a command failure using the CLI error style.
func PrintError(err error) {
	if err != nil {
		printError("Error: %v", err)
	}
}
