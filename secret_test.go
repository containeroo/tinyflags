package tinyflags

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestSecret(t *testing.T) {
	t.Parallel()
	secret := NewSecret("private-token")
	t.Run("formatting", func(t *testing.T) {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d", "%.2s"} {
			if got := fmt.Sprintf(verb, secret); got != redactedSecret {
				t.Errorf("format %s was not redacted", verb)
			}
		}
		if got := fmt.Sprintf("%+v", struct{ Token Secret }{secret}); strings.Contains(got, secret.Reveal()) {
			t.Fatal("nested secret leaked")
		}
	})
	t.Run("serialization", func(t *testing.T) {
		data, err := json.Marshal(secret)
		if err != nil || string(data) != `"[REDACTED]"` {
			t.Fatal("JSON was not redacted")
		}
		text, err := secret.MarshalText()
		if err != nil || string(text) != redactedSecret {
			t.Fatal("text was not redacted")
		}
		yaml, err := secret.MarshalYAML()
		if err != nil || yaml != redactedSecret {
			t.Fatal("YAML was not redacted")
		}
	})
	t.Run("logging", func(t *testing.T) {
		var buf bytes.Buffer
		slog.New(slog.NewJSONHandler(&buf, nil)).Info("test", "token", secret)
		if strings.Contains(buf.String(), secret.Reveal()) || !strings.Contains(buf.String(), redactedSecret) {
			t.Fatal("log was not redacted")
		}
	})
	t.Run("zero", func(t *testing.T) {
		if !(Secret{}).IsZero() || !NewSecret(" \t").IsBlank() || secret.IsZero() || secret.IsBlank() {
			t.Fatal("incorrect empty state")
		}
	})
}

func TestSecretFlag(t *testing.T) {
	t.Parallel()
	t.Run("parse and reset", func(t *testing.T) {
		fs := NewFlagSet("test", ContinueOnError)
		flag := fs.Secret("token", NewSecret("default-token"), "Token").Validate(ExactLength(3)).Finalize(strings.ToUpper)
		if err := fs.Parse([]string{"--token=abc"}); err != nil {
			t.Fatal(err)
		}
		if flag.Value().Reveal() != "ABC" || !flag.Changed() {
			t.Fatal("incorrect parsed value")
		}
		if fs.Overrides()["token"].Value != redactedSecret {
			t.Fatal("override was not redacted")
		}
		if err := fs.Parse(nil); err != nil {
			t.Fatal(err)
		}
		if flag.Value().Reveal() != "default-token" || flag.Changed() {
			t.Fatal("default was not restored")
		}
	})
	t.Run("validation errors", func(t *testing.T) {
		fs := NewFlagSet("test", ContinueOnError)
		fs.Secret("token", Secret{}, "Token").Validate(func(s string) error { return errors.New(s) })
		err := fs.Parse([]string{"--token=private-token"})
		if err == nil || strings.Contains(err.Error(), "private-token") {
			t.Fatal("unsafe validation result")
		}
	})
	t.Run("environment and blank", func(t *testing.T) {
		fs := NewFlagSet("test", ContinueOnError)
		fs.SetGetEnvFn(func(string) string { return "  " })
		fs.Secret("token", Secret{}, "Token").Env("TOKEN").NotBlank()
		if err := fs.Parse(nil); err == nil {
			t.Fatal("blank secret accepted")
		}
	})
	t.Run("command", func(t *testing.T) {
		cmd := NewCommand("test", ContinueOnError)
		var token Secret
		cmd.SecretVar(&token, "token", Secret{}, "Token").Required().NotEmpty()
		if err := cmd.FlagSet.Parse([]string{"--token=abc"}); err != nil {
			t.Fatal(err)
		}
		if token.Reveal() != "abc" {
			t.Fatal("incorrect bound value")
		}
	})
}

func TestSecretStringMaskFn(t *testing.T) {
	t.Parallel()
	mask := func(s string) string { return fmt.Sprintf("length=%d", len(s)) }
	secret := NewSecret("abc").WithStringMaskFn(mask)
	if secret.String() != "length=3" || secret.WithStringMaskFn(nil).String() != redactedSecret {
		t.Fatal("incorrect standalone mask")
	}
	fs := NewFlagSet("test", ContinueOnError)
	flag := fs.Secret("token", NewSecret("default"), "Token").StringMaskFn(mask).Finalize(strings.ToUpper)
	if err := fs.Parse([]string{"--token=abc"}); err != nil {
		t.Fatal(err)
	}
	if flag.Value().String() != "length=3" || flag.Value().Reveal() != "ABC" {
		t.Fatal("incorrect parsed mask")
	}
	if fs.Overrides()["token"].Value != redactedSecret {
		t.Fatal("override must remain redacted")
	}
	if err := fs.Parse(nil); err != nil {
		t.Fatal(err)
	}
	if flag.Value().String() != "length=7" {
		t.Fatal("incorrect default mask")
	}
	flag.StringMaskFn(nil)
	if flag.Value().String() != redactedSecret {
		t.Fatal("mask not reset")
	}
}
