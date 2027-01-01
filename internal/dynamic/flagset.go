package dynamic

import "github.com/containeroo/tinyflags/internal/core"

// FlagSetRef is the subset of FlagSet needed by dynamic flags.
type FlagSetRef interface {
	core.Registry
}
