package env

import (
	"context"
	"os"
	"testing"
)

func mockGetSecretFactoryWithMap(m map[string]string) func(ctx context.Context, secretName string) (string, error) {
	return func(ctx context.Context, secretName string) (string, error) {
		if v, ok := m[secretName]; ok {
			return v, nil
		}
		return "", nil
	}
}

type TestConfig struct {
	Foo string
	Bar int
	Baz bool
}

func TestGet(t *testing.T) {
	origEnv := os.Getenv("ENV")
	os.Setenv("ENV", "dev")
	defer os.Setenv("ENV", origEnv)

	SetProjectID("dummy")
	if Get() != "dev" {
		t.Errorf("expecting environment: got %v want %v", Get(), "dev")
	}
}

func TestIs(t *testing.T) {
	origEnv := os.Getenv("ENV")
	os.Setenv("ENV", "dev")
	defer os.Setenv("ENV", origEnv)

	SetProjectID("dummy")
	table := []struct {
		envir  Environment
		expect bool
	}{
		{Development, true},
		{Stage, false},
		{Production, false},
	}

	for _, a := range table {
		if Is(a.envir) != a.expect {
			t.Errorf("for %q, got %v want %v", a.envir, !a.expect, a.expect)
		}
	}
}

func TestLoad_LocalUsesEnvVars(t *testing.T) {
	os.Setenv("Foo", "localfoo")
	os.Setenv("Bar", "123")
	os.Setenv("Baz", "true")
	defer os.Unsetenv("Foo")
	defer os.Unsetenv("Bar")
	defer os.Unsetenv("Baz")

	origGet := getSecret
	getSecret = func(ctx context.Context, secretName string) (string, error) {
		t.Fatalf("getSecret should not be called in local env")
		return "", nil
	}
	defer func() { getSecret = origGet }()

	origGetEnvFunc := getEnvFunc
	getEnvFunc = func() Environment { return "local" }
	defer func() { getEnvFunc = origGetEnvFunc }()

	var cfg TestConfig
	err := Load(&cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Foo != "localfoo" || cfg.Bar != 123 || cfg.Baz != true {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestLoad_DevUsesSecretManagerAndFallbackToEnv(t *testing.T) {
	os.Setenv("Foo", "envfoo")
	os.Setenv("Bar", "456")
	os.Setenv("Baz", "false")
	defer os.Unsetenv("Foo")
	defer os.Unsetenv("Bar")
	defer os.Unsetenv("Baz")

	secrets := map[string]string{
		"Foo": "secretfoo",
		// Bar is missing, should fallback to env var
		"Baz": "true",
	}
	origGet := getSecret
	getSecret = mockGetSecretFactoryWithMap(secrets)
	defer func() { getSecret = origGet }()

	origGetEnvFunc := getEnvFunc
	getEnvFunc = func() Environment { return "dev" }
	defer func() { getEnvFunc = origGetEnvFunc }()

	var cfg TestConfig
	err := Load(&cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Foo != "secretfoo" {
		t.Errorf("expected Foo from secret manager, got %q", cfg.Foo)
	}
	if cfg.Bar != 456 {
		t.Errorf("expected Bar from env fallback, got %d", cfg.Bar)
	}
	if cfg.Baz != true {
		t.Errorf("expected Baz from secret manager, got %v", cfg.Baz)
	}
}

type Nested struct {
	NestedField    string `envconfig:"NESTED_FIELD" required:"true"`
	OptionalNested string `envconfig:"OPTIONAL_NESTED" required:"false"`
}

type TypesConfig struct {
	StrField      string  `envconfig:"STR_FIELD" required:"true"`
	IntField      int     `envconfig:"INT_FIELD" required:"true"`
	BoolField     bool    `envconfig:"BOOL_FIELD" required:"true"`
	FloatField    float64 `envconfig:"FLOAT_FIELD" required:"true"`
	OptionalField string  `envconfig:"OPTIONAL_FIELD" required:"false"`
	Nested        Nested  `envconfig:"NESTED" required:"true"`
}

func setEnvVars(vars map[string]string) func() {
	for k, v := range vars {
		os.Setenv(k, v)
	}
	return func() {
		for k := range vars {
			os.Unsetenv(k)
		}
	}
}

func TestLoad_Local_AllFieldsPresent(t *testing.T) {
	vars := map[string]string{
		"STR_FIELD":              "foo",
		"INT_FIELD":              "42",
		"BOOL_FIELD":             "true",
		"FLOAT_FIELD":            "3.14",
		"OPTIONAL_FIELD":         "opt",
		"NESTED_NESTED_FIELD":    "nested",
		"NESTED_OPTIONAL_NESTED": "onest",
	}
	cleanup := setEnvVars(vars)
	defer cleanup()

	origGetEnvFunc := getEnvFunc
	getEnvFunc = func() Environment { return "local" }
	defer func() { getEnvFunc = origGetEnvFunc }()

	var cfg TypesConfig
	err := Load(&cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.StrField != "foo" || cfg.IntField != 42 || cfg.BoolField != true || cfg.FloatField != 3.14 || cfg.OptionalField != "opt" || cfg.Nested.NestedField != "nested" || cfg.Nested.OptionalNested != "onest" {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestLoad_Local_RequiredMissing(t *testing.T) {
	vars := map[string]string{
		"STR_FIELD": "foo",
		// INT_FIELD missing
		"BOOL_FIELD":          "true",
		"FLOAT_FIELD":         "3.14",
		"NESTED_NESTED_FIELD": "nested",
	}
	cleanup := setEnvVars(vars)
	defer cleanup()

	origGetEnvFunc := getEnvFunc
	getEnvFunc = func() Environment { return "local" }
	defer func() { getEnvFunc = origGetEnvFunc }()

	var cfg TypesConfig
	err := Load(&cfg)
	if err == nil || err.Error() != "required config INT_FIELD (env var INT_FIELD) is missing" {
		t.Errorf("expected error for missing required INT_FIELD, got: %v", err)
	}
}

func TestLoad_Local_NestedRequiredMissing(t *testing.T) {
	vars := map[string]string{
		"STR_FIELD":   "foo",
		"INT_FIELD":   "42",
		"BOOL_FIELD":  "true",
		"FLOAT_FIELD": "3.14",
		// NESTED_FIELD missing
	}
	cleanup := setEnvVars(vars)
	defer cleanup()

	origGetEnvFunc := getEnvFunc
	getEnvFunc = func() Environment { return "local" }
	defer func() { getEnvFunc = origGetEnvFunc }()

	var cfg TypesConfig
	err := Load(&cfg)
	if err == nil || err.Error() != "required config Nested.NestedField (env var NESTED_NESTED_FIELD) is missing" {
		t.Errorf("expected error for missing required NESTED_NESTED_FIELD, got: %v", err)
	}
}

func TestLoad_Dev_SecretsPresent(t *testing.T) {
	secrets := map[string]string{
		"STR_FIELD":              "foo",
		"INT_FIELD":              "42",
		"BOOL_FIELD":             "true",
		"FLOAT_FIELD":            "3.14",
		"OPTIONAL_FIELD":         "opt",
		"NESTED_NESTED_FIELD":    "nested",
		"NESTED_OPTIONAL_NESTED": "onest",
	}
	origGet := getSecret
	getSecret = mockGetSecretFactoryWithMap(secrets)
	defer func() { getSecret = origGet }()

	origGetEnvFunc := getEnvFunc
	getEnvFunc = func() Environment { return "dev" }
	defer func() { getEnvFunc = origGetEnvFunc }()

	var cfg TypesConfig
	err := Load(&cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.StrField != "foo" || cfg.IntField != 42 || cfg.BoolField != true || cfg.FloatField != 3.14 || cfg.OptionalField != "opt" || cfg.Nested.NestedField != "nested" || cfg.Nested.OptionalNested != "onest" {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestLoad_Dev_SecretMissingFallbackToEnv(t *testing.T) {
	secrets := map[string]string{
		"STR_FIELD": "foo",
		// INT_FIELD missing, should fallback to env var
		"BOOL_FIELD":             "true",
		"FLOAT_FIELD":            "3.14",
		"NESTED_NESTED_FIELD":    "nested",
		"NESTED_OPTIONAL_NESTED": "onest",
	}
	origGet := getSecret
	getSecret = mockGetSecretFactoryWithMap(secrets)
	defer func() { getSecret = origGet }()

	vars := map[string]string{
		"INT_FIELD": "99",
	}
	cleanup := setEnvVars(vars)
	defer cleanup()

	origGetEnvFunc := getEnvFunc
	getEnvFunc = func() Environment { return "dev" }
	defer func() { getEnvFunc = origGetEnvFunc }()

	var cfg TypesConfig
	err := Load(&cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.IntField != 99 {
		t.Errorf("expected INT_FIELD from env fallback, got %d", cfg.IntField)
	}
}

func TestLoad_Dev_RequiredMissing(t *testing.T) {
	secrets := map[string]string{
		"STR_FIELD": "foo",
		// INT_FIELD missing, no env var fallback
		"BOOL_FIELD":   "true",
		"FLOAT_FIELD":  "3.14",
		"NESTED_FIELD": "nested",
	}
	origGet := getSecret
	getSecret = mockGetSecretFactoryWithMap(secrets)
	defer func() { getSecret = origGet }()

	origGetEnvFunc := getEnvFunc
	getEnvFunc = func() Environment { return "dev" }
	defer func() { getEnvFunc = origGetEnvFunc }()

	var cfg TypesConfig
	err := Load(&cfg)
	if err == nil || err.Error() != "required config INT_FIELD (secret INT_FIELD) is missing" {
		t.Errorf("expected error for missing required INT_FIELD, got: %v", err)
	}
}
