package builder

import "github.com/containeroo/tinyflags/internal/core"

type shortAliasRegistry interface {
	RegisterShort(alias string, target *core.BaseFlag)
}

// StaticFlag provides common builder methods for scalar and slice flags.
// The Self type parameter allows fluent methods to return the concrete flag type.
type StaticFlag[T any, Self any] struct {
	meta flagMeta // Shared metadata helpers.
	ptr  *T       // Destination for parsed values.
	self Self     // Concrete flag for fluent returns.
}

// NewStaticFlag returns a DefaultFlag ready for embedding.
// Pass the concrete flag as self to keep fluent chaining on that type.
func NewStaticFlag[T any, Self any](reg core.Registry, bf *core.BaseFlag, ptr *T, self Self) StaticFlag[T, Self] {
	return StaticFlag[T, Self]{meta: flagMeta{registry: reg, bf: bf}, ptr: ptr, self: self}
}

// Short sets the one‐letter alias for this flag.
// Panics if you pass an empty or multi-rune string.
func (b *StaticFlag[T, Self]) Short(s string) Self {
	// count code points, not bytes
	if len([]rune(s)) != 1 {
		panic("Short: alias must be exactly one character")
	}
	if registry, ok := b.meta.registry.(shortAliasRegistry); ok {
		registry.RegisterShort(s, b.meta.bf)
	}
	b.meta.bf.Short = s
	return b.self
}

// Required marks the flag as mandatory.
func (s *StaticFlag[T, Self]) Required() Self {
	s.meta.required()
	return s.self
}

// NotEmpty rejects an explicitly set empty or zero value.
func (s *StaticFlag[T, Self]) NotEmpty() Self {
	s.meta.notEmpty()
	return s.self
}

// NotBlank rejects explicitly set empty or whitespace-only string values.
func (s *StaticFlag[T, Self]) NotBlank() Self {
	s.meta.notBlank()
	return s.self
}

// HideRequired hides the "(Required)" suffix from help.
func (s *StaticFlag[T, Self]) HideRequired() Self {
	s.meta.hideRequired()
	return s.self
}

// Hidden omits the flag from help output.
func (s *StaticFlag[T, Self]) Hidden() Self {
	s.meta.hidden()
	return s.self
}

// Deprecated adds a deprecation notice.
func (s *StaticFlag[T, Self]) Deprecated(reason string) Self {
	s.meta.deprecated(reason)
	return s.self
}

// OneOfGroup assigns this flag to an exclusive group.
func (s *StaticFlag[T, Self]) OneOfGroup(name string) Self {
	s.meta.oneOfGroup(name)
	return s.self
}

// HelpOneOfGroups overrides which one-of groups are shown in help output.
func (s *StaticFlag[T, Self]) HelpOneOfGroups(names ...string) Self {
	s.meta.helpOneOfGroups(names...)
	return s.self
}

// AllOrNone assigns this flag to a require-together group.
func (s *StaticFlag[T, Self]) AllOrNone(name string) Self {
	s.meta.allOrNoneGroup(name)
	return s.self
}

// Env sets a custom environment‐variable key.
func (s *StaticFlag[T, Self]) Env(key string) Self {
	s.meta.env(key)
	return s.self
}

// DisableEnv turns off environment‐variable lookup.
func (s *StaticFlag[T, Self]) DisableEnv() Self {
	s.meta.disableEnv()
	return s.self
}

// HideEnv hides the environment-variable hint in help.
func (s *StaticFlag[T, Self]) HideEnv() Self {
	s.meta.hideEnv()
	return s.self
}

// Placeholder customizes the value placeholder in usage.
func (b *StaticFlag[T, Self]) Placeholder(s string) Self {
	b.meta.placeholder(s)
	return b.self
}

// Section assigns this flag to a help section.
func (b *StaticFlag[T, Self]) Section(name string) Self {
	b.meta.section(name)
	return b.self
}

// Value exposes the underlying pointer for reading.
func (s *StaticFlag[T, Self]) Value() *T {
	return s.ptr
}

// Allowed restricts help to show only these formatted values.
func (s *StaticFlag[T, Self]) Allowed(vals ...string) Self {
	// copy to prevent external mutation
	s.meta.allowed(vals...)
	return s.self
}

// HideAllowed hides the allowed values from help.
func (s *StaticFlag[T, Self]) HideAllowed() Self {
	s.meta.hideAllowed()
	return s.self
}

// HideDefault hides the default value from help output.
func (s *StaticFlag[T, Self]) HideDefault() Self {
	s.meta.hideDefault()
	return s.self
}

// Requires names the other flags that must be set when this flag is set.
func (s *StaticFlag[T, Self]) Requires(names ...string) Self {
	// copy to prevent external mutation
	s.meta.requires(names...)
	return s.self
}

// HideRequires hides the "(Requires)" suffix from help.
func (s *StaticFlag[T, Self]) HideRequires() Self {
	s.meta.hideRequires()
	return s.self
}

// OverriddenValueMaskFn sets a mask function used by Overrides().
func (s *StaticFlag[T, Self]) OverriddenValueMaskFn(fn func(any) any) Self {
	s.meta.maskFn(fn)
	return s.self
}

// Alias accepts another long name and preserves the original name in overrides.
func (s *StaticFlag[T, Self]) Alias(name string) Self {
	s.meta.registry.RegisterAlias(name, s.meta.bf)
	return s.self
}

// EnvAliases tries additional environment keys after the primary key.
func (s *StaticFlag[T, Self]) EnvAliases(keys ...string) Self {
	for _, key := range keys {
		if key == "" {
			panic("tinyflags: empty environment alias")
		}
	}
	s.meta.bf.EnvAliases = append(s.meta.bf.EnvAliases, keys...)
	return s.self
}

// RequiredIf requires an explicit value when condition returns true.
func (s *StaticFlag[T, Self]) RequiredIf(condition func() bool) Self {
	if condition == nil {
		panic("tinyflags: nil RequiredIf condition")
	}
	s.meta.bf.RequiredIf = condition
	return s.self
}

// ConflictsWith rejects flags supplied together, including explicit zero values.
func (s *StaticFlag[T, Self]) ConflictsWith(names ...string) Self {
	s.meta.bf.Conflicts = append(s.meta.bf.Conflicts, names...)
	return s.self
}
