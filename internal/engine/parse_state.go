package engine

import (
	"fmt"

	"github.com/containeroo/tinyflags/internal/core"
)

// resetParseState clears positional args and resets parse lifecycles.
func (f *FlagSet) resetParseState() {
	f.positional = nil
	f.dashDashIndex = 0
	f.dashDashSeen = false
	clear(f.valueOrigins)
	f.visitParseLifecycles(func(lifecycle core.ParseLifecycle) {
		lifecycle.ResetParseState()
	})
}

// applyDefaultFinalizers finalizes untouched default values after parsing.
func (f *FlagSet) applyDefaultFinalizers() {
	f.visitParseLifecycles(func(lifecycle core.ParseLifecycle) {
		lifecycle.ApplyDefaultFinalize()
	})
}

// visitParseLifecycles visits every registered parse lifecycle value.
func (f *FlagSet) visitParseLifecycles(visit func(core.ParseLifecycle)) {
	for _, fl := range f.staticFlagsOrder {
		lifecycle, ok := fl.Value.(core.ParseLifecycle)
		if ok {
			visit(lifecycle)
		}
	}

	for _, group := range f.dynamicGroupsOrder {
		for _, flag := range group.Flags() {
			item := group.Items()[flag.Name]
			lifecycle, ok := item.Value.(core.ParseLifecycle)
			if ok {
				visit(lifecycle)
			}
		}
	}
}

// applyCollectionHooks processes accumulated slices in registration order.
func (f *FlagSet) applyCollectionHooks() error {
	for _, flag := range f.staticFlagsOrder {
		finalizer, ok := flag.Value.(core.CollectionFinalizer)
		if !ok {
			continue
		}
		if err := finalizer.FinalizeCollection(); err != nil {
			return fmt.Errorf("invalid value for flag --%s: %w", flag.Name, err)
		}
	}

	for _, group := range f.dynamicGroupsOrder {
		for _, flag := range group.Flags() {
			finalizer, ok := group.Items()[flag.Name].Value.(core.DynamicCollectionFinalizer)
			if !ok {
				continue
			}
			if err := finalizer.FinalizeCollections(group.Name()); err != nil {
				return err
			}
		}
	}

	return nil
}
