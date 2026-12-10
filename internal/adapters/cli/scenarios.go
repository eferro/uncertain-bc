package cli

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/eferro/uncertain-bc/internal/domain"
)

// formulas is the shared file every scenario may call into; it is loaded
// before any other scenario (ADR 0043, ADR 0054).
const formulas = "formulas"

const scenarioExt = ".ubc"

const questionPrefix = "# Question:"

type unknownScenarioError struct{ name string }

func (e unknownScenarioError) Error() string {
	return fmt.Sprintf("unknown scenario '%s'; ubc --scenarios lists them", e.name)
}

// catalogue is the set of built-in scenarios: formulas.ubc and
// <area>/<name>.ubc, named by their path without the extension (ADR 0054).
type catalogue struct{ files fs.FS }

// catalogue falls back to an empty one, so an App built without scenarios
// (tests, other embedders) reports every name as unknown instead of panicking.
func (a App) catalogue() catalogue {
	if a.Scenarios == nil {
		return catalogue{embed.FS{}}
	}
	return catalogue{a.Scenarios}
}

func (c catalogue) names() []string {
	var names []string
	_ = fs.WalkDir(c.files, ".", func(file string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && path.Ext(file) == scenarioExt && path.Dir(file) != "." {
			names = append(names, strings.TrimSuffix(file, scenarioExt))
		}
		return nil
	})
	return names
}

func (c catalogue) read(name string) (string, error) {
	content, err := fs.ReadFile(c.files, name+scenarioExt)
	if err != nil {
		return "", unknownScenarioError{name}
	}
	return string(content), nil
}

// sources is the program --scenario runs: the shared formulas, then the
// scenario itself.
func (c catalogue) sources(name string) ([]source, error) {
	if name == "" {
		return nil, nil
	}
	var sources []source
	for _, part := range scenarioParts(name) {
		program, err := c.read(part)
		if err != nil {
			return nil, unknownScenarioError{name}
		}
		sources = append(sources, source{name: part, program: program})
	}
	return sources, nil
}

func scenarioParts(name string) []string {
	if name == formulas {
		return []string{formulas}
	}
	return []string{formulas, name}
}

func (c catalogue) list(stdout io.Writer) int {
	names := c.names()
	width := 0
	for _, name := range names {
		width = max(width, len(name))
	}
	for _, name := range names {
		program, _ := c.read(name)
		line := fmt.Sprintf("%-*s   %s", width, name, question(program))
		fmt.Fprintln(stdout, strings.TrimRight(line, " "))
	}
	return exitOK
}

func (c catalogue) printSource(name string, stdout, stderr io.Writer) int {
	program, err := c.read(name)
	if err != nil {
		fmt.Fprintf(stderr, "ubc: %v\n", err)
		return exitUsageError
	}
	fmt.Fprint(stdout, c.selfContained(name, program))
	return exitOK
}

// selfContained copies into a scenario the shared formulas it uses, so the
// printed file runs with a plain `ubc FILE` (ADR 0071).
func (c catalogue) selfContained(name, program string) string {
	if name == formulas {
		return program
	}
	shared, _ := c.read(formulas)
	used := usedDefinitions(definitions(shared), program)
	if len(used) == 0 {
		return program
	}
	header, rest := splitHeader(program)
	return header + sharedFormulasNote + strings.Join(used, "") + "\n" + rest
}

const sharedFormulasNote = "" +
	"# Shared formulas used below, copied from `ubc --scenario-source formulas`\n" +
	"# so that this file runs on its own.\n"

// definition is one statement of the shared formulas: the name it defines,
// the line itself and the comment paragraph just above it, if any.
type definition struct {
	name, text string
	uses       []string
}

func definitions(shared string) []definition {
	var defs []definition
	doc := ""
	for _, line := range strings.SplitAfter(shared, "\n") {
		switch trimmed := strings.TrimSpace(line); {
		case trimmed == "":
			doc = ""
		case strings.HasPrefix(trimmed, "#"):
			doc += line
		default:
			defs = append(defs, newDefinition(doc, line))
			doc = ""
		}
	}
	return defs
}

func newDefinition(doc, line string) definition {
	names, _ := domain.Names(line)
	text := line
	if doc != "" {
		text = "\n" + doc + line
	}
	return definition{name: names[0], text: text, uses: names[1:]}
}

// usedDefinitions walks the formulas backwards, so a formula that another
// needed one calls is needed too: the shared file defines before it uses.
func usedDefinitions(defs []definition, program string) []string {
	names, _ := domain.Names(program)
	needed := map[string]bool{}
	for _, name := range names {
		needed[name] = true
	}
	var used []string
	for i := len(defs) - 1; i >= 0; i-- {
		if needed[defs[i].name] {
			used = append([]string{defs[i].text}, used...)
			for _, name := range defs[i].uses {
				needed[name] = true
			}
		}
	}
	return used
}

// splitHeader cuts a scenario after its leading comment block, ending the
// header with one blank line and dropping the blank lines that follow it.
func splitHeader(program string) (header, rest string) {
	lines := strings.SplitAfter(program, "\n")
	end := 0
	for end < len(lines) && strings.HasPrefix(lines[end], "#") {
		end++
	}
	header = strings.Join(lines[:end], "")
	if header != "" {
		header += "\n"
	}
	return header, strings.TrimLeft(strings.Join(lines[end:], ""), "\n")
}

// question reads the "# Question:" paragraph of the scenario template
// (ADR 0042): the comment lines from that prefix up to the first empty one.
func question(program string) string {
	_, rest, found := strings.Cut(program, questionPrefix)
	if !found {
		return ""
	}
	first, rest, _ := strings.Cut(rest, "\n")
	words := strings.Fields(first)
	for _, line := range strings.Split(rest, "\n") {
		text, comment := strings.CutPrefix(line, "#")
		if !comment || strings.TrimSpace(text) == "" {
			break
		}
		words = append(words, strings.Fields(text)...)
	}
	return capitalise(strings.Join(words, " "))
}

func capitalise(text string) string {
	first, size := utf8.DecodeRuneInString(text)
	if size == 0 {
		return text
	}
	return string(unicode.ToUpper(first)) + text[size:]
}
