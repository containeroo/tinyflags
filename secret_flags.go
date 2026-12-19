package tinyflags

import "github.com/containeroo/tinyflags/internal/scalar"

// SecretFlag is a flag that stores a Secret and accepts string validation and finalization hooks.
type SecretFlag = scalar.SecretFlag[Secret]

// SecretVar defines a secret flag and binds it to the given pointer.
func (f *FlagSet) SecretVar(ptr *Secret, name string, def Secret, usage string) *SecretFlag {
	return scalar.RegisterSecret(f.impl, ptr, name, usage, def, func(raw string) Secret { return NewSecret(raw).WithStringMaskFn(defaultSecretMask(def)) }, Secret.Reveal, Secret.WithStringMaskFn, redactedSecret)
}

// Secret defines a secret flag and returns its handle.
func (f *FlagSet) Secret(name string, def Secret, usage string) *SecretFlag {
	return f.SecretVar(new(Secret), name, def, usage)
}

// defaultSecretMask returns the mask configured on the default secret.
func defaultSecretMask(s Secret) func(string) string {
	if s.mask == nil {
		return nil
	}
	return *s.mask
}
