package command

import (
	"strings"

	positional "github.com/pasataleo/go-config/pkg/args"
)

type argumentDoc struct {
	Name    string
	Usage   string
	Default string
}

func (command *Command) usageArguments() string {
	words := make([]string, 0, len(command.arguments)+1)
	for _, argument := range command.arguments {
		words = append(words, usageArgument(argument))
	}
	if command.UnclaimedArguments != "" {
		words = append(words, "["+command.UnclaimedArguments+"...]")
	}
	return strings.Join(words, " ")
}

func usageArgument(argument positional.Arg) string {
	switch {
	case argument.Required && argument.Repeated:
		return "<" + argument.Name + ">..."
	case argument.Required:
		return "<" + argument.Name + ">"
	case argument.Repeated:
		return "[" + argument.Name + "...]"
	default:
		return "[" + argument.Name + "]"
	}
}

func (commands *Commands) printArguments(docs []argumentDoc) {
	if len(docs) == 0 {
		return
	}
	width := 0
	for _, doc := range docs {
		width = max(width, len(doc.Name))
	}
	commands.Println()
	commands.Println("Arguments:")
	for _, doc := range docs {
		if desc := annotate(doc.Usage, doc.Default, ""); desc != "" {
			commands.Printf("  %-*s  %s\n", width, doc.Name, desc)
		} else {
			commands.Printf("  %s\n", doc.Name)
		}
	}
}

func documentArguments(arguments []positional.Arg, meta map[string]map[string]interface{}) []argumentDoc {
	docs := make([]argumentDoc, 0, len(arguments))
	for _, argument := range arguments {
		sources := meta[argument.Path]
		usage, _ := sources["usage"].(string)
		def, _ := sources["defaults"].(string)
		docs = append(docs, argumentDoc{Name: argument.Name, Usage: usage, Default: def})
	}
	return docs
}
