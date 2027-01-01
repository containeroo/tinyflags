package tinyflags

// Command represents a command or subcommand with local and persistent flags.
type Command struct {
	*FlagSet          // Flags defined for this command.
	generation uint64 // Parse count on the root, used to invalidate live handlers.

	name         string              // Command token used to select this command.
	summary      string              // Short help text for the command.
	handling     ErrorHandling       // Error policy inherited by this command's flag set.
	requireChild bool                // Whether selecting this command requires a child command.
	parent       *Command            // Parent command, if any.
	globals      *FlagSet            // Root-level flags inherited by this command.
	children     map[string]*Command // Children indexed by command token.
	order        []*Command          // Children in registration order.
	selected     *Command            // Most recently selected descendant.
	builder      commandBuilder      // Factory that builds this command's runner.
}

// NewCommand creates a new root command.
func NewCommand(name string, handling ErrorHandling) *Command {
	local := NewFlagSet(name, handling)
	return &Command{
		FlagSet:  local,
		name:     name,
		handling: handling,
		globals:  local,
		children: make(map[string]*Command),
	}
}

// Command creates a nested subcommand with the given name and summary.
func (c *Command) Command(name string, summary string) *Command {
	fullName := c.FullName() + " " + name
	child := &Command{
		FlagSet:  NewFlagSet(fullName, c.handling),
		name:     name,
		summary:  summary,
		handling: c.handling,
		parent:   c,
		globals:  NewFlagSet(fullName, c.handling),
		children: make(map[string]*Command),
	}
	child.impl.InheritEnvPrefix(c.impl)
	child.globals.impl.InheritEnvPrefix(child.impl)
	c.children[name] = child
	c.order = append(c.order, child)
	return child
}

// Globals returns the persistent flag set for this command subtree.
func (c *Command) Globals() *FlagSet {
	return c.globals
}

// RequireCommand enforces that one direct or nested child command must be selected.
func (c *Command) RequireCommand() *Command {
	c.requireChild = true
	return c
}

// MinPositional sets the minimum number of positional arguments.
func (c *Command) MinPositional(n int) *Command {
	c.FlagSet.MinPositional(n)
	return c
}

// ExactPositional sets the exact number of positional arguments.
func (c *Command) ExactPositional(n int) *Command {
	c.FlagSet.ExactPositional(n)
	return c
}

// MaxPositional sets the maximum number of positional arguments.
func (c *Command) MaxPositional(n int) *Command {
	c.FlagSet.MaxPositional(n)
	return c
}

// NoPositional rejects all positional arguments.
func (c *Command) NoPositional() *Command {
	c.FlagSet.NoPositional()
	return c
}

// RequirePositional sets the minimum number of positional arguments.
//
// Deprecated: use MinPositional instead.
func (c *Command) RequirePositional(n int) *Command {
	c.FlagSet.MinPositional(n)
	return c
}

// SelectedCommand returns the leaf command selected during the last parse.
func (c *Command) SelectedCommand() *Command {
	return c.selected
}

// Commands returns child commands in registration order.
func (c *Command) Commands() []*Command {
	return c.order
}

// Summary returns the short summary used in command listings.
func (c *Command) Summary() string {
	return c.summary
}

// Name returns the command segment name.
func (c *Command) Name() string {
	return c.name
}

// FullName returns the full command path.
func (c *Command) FullName() string {
	if c.parent == nil {
		return c.name
	}
	return c.parent.FullName() + " " + c.name
}

// root returns the command that owns the parse generation.
func (c *Command) root() *Command {
	for c.parent != nil {
		c = c.parent
	}
	return c
}
