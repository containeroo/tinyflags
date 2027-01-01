package core

// BaseFlag holds metadata for a single flag.
type BaseFlag struct {
	Conflicts    []string           // Canonical names that cannot be supplied with this flag.
	RequiredIf   func() bool        // Predicate evaluated after flags and environment values are loaded.
	EnvAliases   []string           // Fallback environment keys in priority order.
	Aliases      []string           // Alternate long names for the same static flag.
	Name         string             // Long name (e.g. "verbose").
	Short        string             // Short alias (single letter, e.g. "v").
	Usage        string             // Brief description shown in help.
	Value        Value              // Underlying value handler (scalar, slice, or dynamic).
	Sensitive    bool               // Prevents disclosure through override reporting.
	Hidden       bool               // If true, omit from help.
	DisableEnv   bool               // If true, disallow ENV lookup.
	EnvKey       string             // Custom environment variable (overrides derived key).
	HideEnv      bool               // If true, hide ENV key from help.
	Deprecated   string             // If non‐empty, show deprecation notice.
	Required     bool               // Mark flag as required.
	NotEmpty     bool               // Reject explicitly set empty/zero values.
	NotBlank     bool               // Reject explicitly set blank string values.
	HideRequired bool               // Hide “(Required)” in help.
	Placeholder  string             // Placeholder for the value (e.g. "FILE").
	Allowed      []string           // Allowed string values (help only).
	HideAllowed  bool               // Hide allowed values from help.
	OneOfGroups  []*OneOfGroupGroup // OneOfGroup group memberships.
	HelpOneOf    []*OneOfGroupGroup // Optional help-visible OneOfGroup memberships.
	AllOrNone    *AllOrNoneGroup    // AllOrNone group membership.
	Requires     []string           // Names of flags this flag requires
	HideRequires bool               // Hide “(Requires)” in help.
	HideDefault  bool               // Hide default value in help.
	Section      string             // Optional section name for grouping in help.
	MaskFn       func(any) any      // Optional mask for overridden values.
	HelpOneOfSet bool               // Whether HelpOneOf overrides default OneOf help rendering.
}
