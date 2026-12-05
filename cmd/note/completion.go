package main

import (
	"fmt"
	"io"
	"strings"
)

// shells lists the shells `note completion` supports.
var shells = []string{"bash", "zsh", "fish"}

type commandInfo struct{ name, desc string }

// allCommands lists every subcommand, board commands first, for usage and
// completion. Completion scripts are generated from it so they never drift
// from the commands the binary actually accepts.
func allCommands() []commandInfo {
	infos := make([]commandInfo, 0, len(boardCommands)+len(builtinCommands))
	for _, c := range boardCommands {
		infos = append(infos, commandInfo{c.name, c.desc})
	}
	return append(infos, builtinCommands...)
}

var builtinCommands = []commandInfo{
	{"daemon", "Run scheduled jobs continuously"},
	{"movie", "Pause automatic display updates temporarily"},
	{"status", "Preview all subcommands without sending"},
	{"completion", "Print shell completion script"},
}

func commandNames() []string {
	cmds := allCommands()
	names := make([]string, len(cmds))
	for i, c := range cmds {
		names[i] = c.name
	}
	return names
}

// shellQuote single-quotes s for POSIX shells and fish.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func writeCompletion(w io.Writer, shell string) error {
	var b strings.Builder
	switch shell {
	case "bash":
		fmt.Fprintf(&b, `_note_completions() {
    local cur="${COMP_WORDS[COMP_CWORD]}"
    local prev="${COMP_WORDS[COMP_CWORD-1]}"
    case "${prev}" in
        pattern) COMPREPLY=($(compgen -W %s -- "${cur}")) ;;
        completion) COMPREPLY=($(compgen -W %s -- "${cur}")) ;;
        *) COMPREPLY=($(compgen -W %s -- "${cur}")) ;;
    esac
}
complete -F _note_completions note
`, shellQuote(strings.Join(patternChoices, " ")), shellQuote(strings.Join(shells, " ")), shellQuote(strings.Join(commandNames(), " ")))
	case "zsh":
		b.WriteString("#compdef note\n_note() {\n    local -a cmds\n    cmds=(\n")
		for _, c := range allCommands() {
			fmt.Fprintf(&b, "        %s\n", shellQuote(c.name+":"+strings.ToLower(c.desc)))
		}
		fmt.Fprintf(&b, `    )
    if (( CURRENT == 2 )); then
        _describe 'command' cmds
    elif [[ ${words[2]} == pattern ]]; then
        _values 'pattern' %s
    elif [[ ${words[2]} == completion ]]; then
        _values 'shell' %s
    fi
}
_note
`, strings.Join(patternChoices, " "), strings.Join(shells, " "))
	case "fish":
		b.WriteString("complete -c note -f\n")
		for _, c := range allCommands() {
			fmt.Fprintf(&b, "complete -c note -n __fish_use_subcommand -a %s -d %s\n", c.name, shellQuote(c.desc))
		}
		fmt.Fprintf(&b, "complete -c note -n '__fish_seen_subcommand_from pattern' -a %s\n", shellQuote(strings.Join(patternChoices, " ")))
		fmt.Fprintf(&b, "complete -c note -n '__fish_seen_subcommand_from completion' -a %s\n", shellQuote(strings.Join(shells, " ")))
	default:
		return fmt.Errorf("unknown shell %q (use %s)", shell, strings.Join(shells, ", "))
	}
	_, err := io.WriteString(w, b.String())
	return err
}
