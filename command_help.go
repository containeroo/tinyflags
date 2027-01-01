package tinyflags

import (
	"fmt"
	"io"
	"strings"
)

// HelpText renders help for the selected command when available, otherwise the receiver.
func (c *Command) HelpText() string {
	target := c
	if c != nil && c.selected != nil {
		target = c.selected
	}
	if target == nil {
		return ""
	}
	return renderCommandHelp(target)
}

// WriteHelp writes the rendered help text to w.
func (c *Command) WriteHelp(w io.Writer) error {
	if w == nil {
		return nil
	}
	_, err := io.WriteString(w, c.HelpText())
	return err
}

// renderCommandHelp renders local help plus any child command listing.
func renderCommandHelp(cmd *Command) string {
	helpText := renderLocalHelp(cmd.FlagSet)
	lines := strings.Split(strings.TrimRight(helpText, "\n"), "\n")
	if len(cmd.order) > 0 && len(lines) > 0 {
		lines[0] = renderUsageLine(cmd)
	}

	var b strings.Builder
	b.WriteString(strings.Join(lines, "\n"))
	if len(cmd.order) > 0 {
		b.WriteString("\n\nCommands:\n")
		width := longestCommandName(cmd.order)
		for _, child := range cmd.order {
			fmt.Fprintf(&b, "  %-*s  %s\n", width, child.name, child.summary)
		}
	}
	b.WriteString("\n")
	return b.String()
}

// renderLocalHelp renders help text for one command-local flag set.
func renderLocalHelp(fs *FlagSet) string {
	if fs == nil || fs.impl == nil {
		return ""
	}
	return fs.impl.RenderHelpText()
}

// renderUsageLine builds the usage line for a command help screen.
func renderUsageLine(cmd *Command) string {
	usage := "Usage: " + cmd.FullName()
	if hasAnyVisibleFlags(cmd.FlagSet) {
		usage += " [flags]"
	}
	if len(cmd.order) > 0 {
		usage += " <command>"
	}
	return usage
}

// hasAnyVisibleFlags reports whether a local command help screen has visible flags.
func hasAnyVisibleFlags(fs *FlagSet) bool {
	for _, fl := range fs.impl.OrderedStaticFlags() {
		if !fl.Hidden {
			return true
		}
	}
	for _, group := range fs.impl.DynamicGroups() {
		if group.IsHidden() {
			continue
		}
		for _, fl := range group.DynamicFlags() {
			if !fl.Hidden {
				return true
			}
		}
	}
	return false
}

// longestCommandName returns the widest child command name for aligned help output.
func longestCommandName(commands []*Command) int {
	width := 0
	for _, cmd := range commands {
		if len(cmd.name) > width {
			width = len(cmd.name)
		}
	}
	return width
}
