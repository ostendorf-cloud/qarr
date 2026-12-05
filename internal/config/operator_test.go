// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/govue/operator"
	"github.com/ostendorf-cloud/qarr/internal/config"
)

// fixtureOperatorEnv is an operator no test takes from a real deployment. The
// domain is the reserved example.test.
var fixtureOperatorEnv = map[string]string{
	operator.EnvName:               "Erika Mustermann",
	operator.EnvStreet:             "Musterstrasse 12",
	operator.EnvPostalCode:         "10115",
	operator.EnvCity:               "Berlin",
	operator.EnvEmail:              "operator@example.test",
	operator.EnvCountry:            "Germany",
	operator.EnvPhone:              "+49 30 1234567",
	operator.EnvRepresentative:     "Max Beispiel",
	operator.EnvRegister:           "Amtsgericht Berlin, HRB 000000",
	operator.EnvVATID:              "DE000000000",
	operator.EnvContentResponsible: "Johanna Beispiel, Musterweg 3, 10115 Berlin",
	operator.EnvDataProtection:     "datenschutz@example.test",
}

// requiredOperatorVars are the variables a deployment must set.
var requiredOperatorVars = []string{
	operator.EnvName, operator.EnvStreet, operator.EnvPostalCode, operator.EnvCity, operator.EnvEmail,
}

// noFixture is a getenv that answers only for the keys in values, so a test
// can start from an environment with no operator at all.
func noFixture(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestLoad_Operator(t *testing.T) {
	t.Parallel()

	t.Run("every variable is read into its field", func(t *testing.T) {
		t.Parallel()

		cfg, err := config.Load(env(nil))
		if err != nil {
			t.Fatalf("Load() = %v, want none", err)
		}
		want := operator.Operator{
			Name:               "Erika Mustermann",
			Street:             "Musterstrasse 12",
			PostalCode:         "10115",
			City:               "Berlin",
			Email:              "operator@example.test",
			Country:            "Germany",
			Phone:              "+49 30 1234567",
			Representative:     "Max Beispiel",
			Register:           "Amtsgericht Berlin, HRB 000000",
			VATID:              "DE000000000",
			ContentResponsible: "Johanna Beispiel, Musterweg 3, 10115 Berlin",
			DataProtection:     "datenschutz@example.test",
		}
		if cfg.Operator != want {
			t.Error("Operator differs from the fixture, a variable is read into the wrong field")
		}
	})

	t.Run("the optional variables may all be absent", func(t *testing.T) {
		t.Parallel()

		values := map[string]string{}
		for _, name := range requiredOperatorVars {
			values[name] = fixtureOperatorEnv[name]
		}
		cfg, err := config.Load(noFixture(values))
		if err != nil {
			t.Fatalf("Load() = %v, want none", err)
		}
		if cfg.Operator.Phone != "" || cfg.Operator.VATID != "" || cfg.Operator.DataProtection != "" {
			t.Errorf("an unset optional variable filled a field")
		}
	})

	for _, name := range requiredOperatorVars {
		t.Run("refuses to start without "+name, func(t *testing.T) {
			t.Parallel()

			_, err := config.Load(env(map[string]string{name: ""}))
			assertFieldError(t, err, name, operator.ErrRequired)
		})
	}

	t.Run("refuses to start with no operator at all", func(t *testing.T) {
		t.Parallel()

		_, err := config.Load(noFixture(nil))
		for _, name := range requiredOperatorVars {
			assertFieldError(t, err, name, operator.ErrRequired)
		}
	})

	t.Run("refuses a placeholder", func(t *testing.T) {
		t.Parallel()

		_, err := config.Load(env(map[string]string{operator.EnvCity: "[City]", operator.EnvName: "TODO"}))
		assertFieldError(t, err, operator.EnvCity, operator.ErrPlaceholder)
		assertFieldError(t, err, operator.EnvName, operator.ErrPlaceholder)
	})

	t.Run("refuses a placeholder in an optional variable", func(t *testing.T) {
		t.Parallel()

		_, err := config.Load(env(map[string]string{operator.EnvPhone: "changeme"}))
		assertFieldError(t, err, operator.EnvPhone, operator.ErrPlaceholder)
	})

	t.Run("refuses an email address with no domain dot", func(t *testing.T) {
		t.Parallel()

		_, err := config.Load(env(map[string]string{operator.EnvEmail: "operator@localhost"}))
		assertFieldError(t, err, operator.EnvEmail, operator.ErrInvalidEmail)
	})

	t.Run("reports it together with another refused setting", func(t *testing.T) {
		t.Parallel()

		_, err := config.Load(env(map[string]string{operator.EnvName: "", "LOG_LEVEL": "trace"}))
		assertFieldError(t, err, operator.EnvName, operator.ErrRequired)
		if err == nil || !strings.Contains(err.Error(), "LOG_LEVEL") {
			t.Errorf("Load() = %v, want the log level named as well", err)
		}
	})

	t.Run("never repeats a value", func(t *testing.T) {
		t.Parallel()

		secret := "[Hidden Name]"
		_, err := config.Load(env(map[string]string{operator.EnvName: secret}))
		if err == nil {
			t.Fatal("Load() = nil, want a placeholder refusal")
		}
		if strings.Contains(err.Error(), secret) {
			t.Errorf("the error repeats the value: %v", err)
		}
	})

	t.Run("the loaded config never prints the operator", func(t *testing.T) {
		t.Parallel()

		cfg, err := config.Load(env(nil))
		if err != nil {
			t.Fatalf("Load() = %v", err)
		}
		for _, verb := range []string{"%v", "%+v", "%#v"} {
			out := fmt.Sprintf(verb, cfg)
			for _, name := range []string{"Erika Mustermann", "operator@example.test", "Musterstrasse"} {
				if strings.Contains(out, name) {
					t.Errorf("%s of the config prints %q", verb, name)
				}
			}
		}
	})
}

// assertFieldError checks that err holds a refusal of the variable for the
// rule, through the typed error of govue and not its message.
func assertFieldError(t *testing.T, err error, variable string, rule error) {
	t.Helper()
	if err == nil {
		t.Fatalf("Load() = nil error, want %s refused with %v", variable, rule)
	}
	for _, fe := range fieldErrors(err) {
		if fe.Variable == variable && errors.Is(fe, rule) {
			return
		}
	}
	t.Errorf("Load() = %v, want %s refused with %v", err, variable, rule)
}

// fieldErrors lists every *operator.FieldError in a joined error tree.
func fieldErrors(err error) []*operator.FieldError {
	var out []*operator.FieldError
	var walk func(error)
	walk = func(e error) {
		if e == nil {
			return
		}
		// A joined error holds the refusals as children, so descend first.
		var joined interface{ Unwrap() []error }
		if errors.As(e, &joined) {
			for _, c := range joined.Unwrap() {
				walk(c)
			}
			return
		}
		var fe *operator.FieldError
		if errors.As(e, &fe) {
			out = append(out, fe)
		}
	}
	walk(err)
	return out
}
