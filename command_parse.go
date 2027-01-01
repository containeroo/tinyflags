package tinyflags

import (
	"errors"
	"github.com/containeroo/tinyflags/internal/core"
	"strings"
)

// Parse selects a command path and parses matching local and persistent flags.
func (c *Command) Parse(args []string) error {
	c.selected = c
	state := commandParseState{
		argsBySet: make(map[*FlagSet][]string),
	}

	current := c
	for i := 0; i < len(args); i++ {
		arg := args[i]

		if arg == "--" {
			for _, literal := range args[i:] {
				state.append(current.FlagSet, literal)
			}
			break
		}

		if arg == "--help" || arg == "-h" {
			state.helpTarget = current
			continue
		}
		if arg == "--version" {
			state.versionRequested = true
			continue
		}

		if child, ok := current.children[arg]; ok && !strings.HasPrefix(arg, "-") {
			// Bare child names advance the command cursor instead of becoming positionals.
			current = child
			continue
		}

		if strings.HasPrefix(arg, "--") {
			owner, flag := current.resolveLongArg(arg)
			if owner == nil || flag == nil {
				state.append(ownerOrCurrent(owner, current), arg)
				continue
			}

			state.append(owner, arg)
			// Route the following token with the same owner when the flag consumes a value.
			if !strings.Contains(arg, "=") && flagConsumesValue(flag) && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				state.append(owner, args[i])
			}
			continue
		}

		if strings.HasPrefix(arg, "-") && arg != "-" {
			consumed := current.routeShortArgs(arg, args, &i, &state)
			if consumed {
				continue
			}
		}

		state.append(current.FlagSet, arg)
	}

	c.selected = current
	if state.versionRequested {
		return c.FlagSet.Parse([]string{"--version"})
	}
	if state.helpTarget != nil {
		return RequestHelp(renderCommandHelp(state.helpTarget))
	}

	var errs []error
	for _, cmd := range c.commandPathTo(current) {
		for _, fs := range cmd.parseScopes() {
			if err := fs.Parse(state.argsBySet[fs]); err != nil {
				errs = append(errs, err)
				if c.handling != ContinueOnError {
					return err
				}
			}
		}
	}
	if err := c.missingRequiredCommand(current); err != nil {
		errs = append(errs, err)
		if c.handling != ContinueOnError {
			return err
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// commandParseState collects routed arguments and built-in requests for one parse.
type commandParseState struct {
	argsBySet        map[*FlagSet][]string // Arguments routed to each participating flag set.
	helpTarget       *Command              // Command whose help was requested.
	versionRequested bool                  // Whether built-in version output was requested.
}

// append records one routed argument for a specific flag set.
func (s *commandParseState) append(fs *FlagSet, arg string) {
	if fs == nil {
		return
	}
	s.argsBySet[fs] = append(s.argsBySet[fs], arg)
}

// parseScopes returns the flag sets that must parse for this command node.
func (c *Command) parseScopes() []*FlagSet {
	if c.parent == nil || c.globals == c.FlagSet {
		return []*FlagSet{c.FlagSet}
	}
	return []*FlagSet{c.globals, c.FlagSet}
}

// commandPathTo returns the command chain from the receiver to the target.
func (c *Command) commandPathTo(target *Command) []*Command {
	var path []*Command
	for cur := target; cur != nil; cur = cur.parent {
		path = append(path, cur)
		if cur == c {
			break
		}
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

// missingRequiredCommand reports when a command that requires a child was selected.
func (c *Command) missingRequiredCommand(selected *Command) error {
	for _, cmd := range c.commandPathTo(selected) {
		if cmd == nil || !cmd.requireChild {
			continue
		}
		if cmd == selected && len(cmd.order) > 0 {
			return &UsageError{
				Err:  &CommandRequired{Command: cmd.FullName()},
				Help: renderCommandHelp(cmd),
			}
		}
	}
	return nil
}

// availableFlagSets returns local and inherited persistent flag sets in lookup order.
func (c *Command) availableFlagSets() []*FlagSet {
	scopes := []*FlagSet{c.FlagSet}
	if c.parent != nil && c.globals != c.FlagSet {
		scopes = append(scopes, c.globals)
	}
	for parent := c.parent; parent != nil; parent = parent.parent {
		if parent.globals != nil {
			scopes = append(scopes, parent.globals)
		}
	}
	return scopes
}

// resolveLongArg finds which flag set owns a long-form flag token.
func (c *Command) resolveLongArg(arg string) (*FlagSet, *core.BaseFlag) {
	name := strings.TrimPrefix(arg, "--")
	if eq := strings.Index(name, "="); eq >= 0 {
		name = name[:eq]
	}
	parts := strings.Split(name, ".")

	for _, fs := range c.availableFlagSets() {
		if fl := fs.impl.LookupFlag(name); fl != nil {
			return fs, fl
		}
		if len(parts) == 3 {
			if fl := lookupDynamicFlag(fs, parts[0], parts[2]); fl != nil {
				return fs, fl
			}
		}
	}
	return nil, nil
}

// resolveShortFlag finds which flag set owns a short-form flag token.
func (c *Command) resolveShortFlag(short string) (*FlagSet, *core.BaseFlag) {
	for _, fs := range c.availableFlagSets() {
		for _, fl := range fs.impl.OrderedStaticFlags() {
			if fl.Short == short {
				return fs, fl
			}
		}
	}
	return nil, nil
}

// routeShortArgs routes grouped short options to the owning flag sets.
func (c *Command) routeShortArgs(arg string, args []string, i *int, state *commandParseState) bool {
	shorts := strings.TrimPrefix(arg, "-")
	if shorts == "" {
		return false
	}

	for idx := 0; idx < len(shorts); idx++ {
		short := string(shorts[idx])
		owner, fl := c.resolveShortFlag(short)
		if owner == nil || fl == nil {
			state.append(c.FlagSet, arg)
			return true
		}

		if flagConsumesValue(fl) {
			if idx < len(shorts)-1 {
				state.append(owner, "-"+short+shorts[idx+1:])
				return true
			}
			state.append(owner, "-"+short)
			if *i+1 < len(args) && !strings.HasPrefix(args[*i+1], "-") {
				*i++
				state.append(owner, args[*i])
			}
			return true
		}

		state.append(owner, "-"+short)
	}

	return true
}

// flagConsumesValue reports whether a flag expects a following value token.
func flagConsumesValue(fl *core.BaseFlag) bool {
	if fl == nil || fl.Value == nil {
		return false
	}
	if _, ok := fl.Value.(core.Incrementable); ok {
		return false
	}
	if b, ok := fl.Value.(core.StrictBool); ok && !b.IsStrictBool() {
		return false
	}
	return true
}

// lookupDynamicFlag resolves a dynamic field inside one dynamic group.
func lookupDynamicFlag(fs *FlagSet, groupName, field string) *core.BaseFlag {
	for _, group := range fs.impl.DynamicGroups() {
		if group.Name() != groupName {
			continue
		}
		return group.LookupFlag(field)
	}
	return nil
}

// ownerOrCurrent falls back to the current command's local flag set when unset.
func ownerOrCurrent(owner *FlagSet, current *Command) *FlagSet {
	if owner != nil {
		return owner
	}
	return current.FlagSet
}
