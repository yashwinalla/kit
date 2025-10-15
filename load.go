package env

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"strconv"
)

// Load fetches secrets from Google Secret Manager and populates the struct fields.
// If env is "local", it loads from os.Getenv(envvar) (e.g., .envrc or process env) only.
// Supports nested structs and envconfig tags for env var names.
// Supported field types: string, int, int64, bool, float32, float64
func Load(v interface{}) error {
	return loadValue(reflect.ValueOf(v), "", "")
}

// loadValue recursively loads config values into struct fields.
func loadValue(val reflect.Value, parentTag string, parentPath string) error {
	if val.Kind() != reflect.Ptr || val.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("Load expects a pointer to a struct")
	}
	val = val.Elem()
	typ := val.Type()
	ctx := context.Background()

	isLocal := string(Get()) == "local"

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)
		if !field.CanSet() {
			continue
		}

		// Handle nested structs recursively
		if field.Kind() == reflect.Struct {
			parent := fieldType.Tag.Get("envconfig")
			if parent == "" {
				parent = fieldType.Name
			}
			newParentTag := parentTag
			if newParentTag != "" {
				newParentTag = newParentTag + "_" + parent
			} else {
				newParentTag = parent
			}
			newParentPath := parentPath
			if newParentPath != "" {
				newParentPath = newParentPath + "." + fieldType.Name
			} else {
				newParentPath = fieldType.Name
			}
			if err := loadValue(field.Addr(), newParentTag, newParentPath); err != nil {
				return err
			}
			continue
		}

		// Resolve env var/secret names and full path
		envVarName, secretName, fullPath := resolveNames(fieldType, parentTag, parentPath)
		required := fieldType.Tag.Get("required") == "true"

		// Fetch value from env or secret manager
		var value string
		var found bool
		if isLocal {
			value = os.Getenv(envVarName)
			found = value != ""
		} else {
			secretValue, err := getSecret(ctx, secretName)
			if err == nil && secretValue != "" {
				value = secretValue
				found = true
			} else {
				value = os.Getenv(envVarName)
				found = value != ""
			}
		}

		if !found {
			if required {
				location := "env var"
				if !isLocal {
					location = "secret"
				}
				return fmt.Errorf("required config %s (%s %s) is missing", fullPath, location, isLocalOrSecretName(isLocal, envVarName, secretName))
			}
			continue
		}
		value = trimQuotes(value)

		// Set the field value using a helper
		if err := setFieldValue(field, value, envVarName); err != nil {
			return err
		}
	}
	return nil
}

// resolveNames determines the env var name, secret name, and full path for a field.
func resolveNames(fieldType reflect.StructField, parentTag, parentPath string) (envVarName, secretName, fullPath string) {
	tag := fieldType.Tag.Get("envconfig")
	if tag == "" {
		tag = fieldType.Name
	}
	if parentTag != "" {
		envVarName = parentTag + "_" + tag
		secretName = parentTag + "_" + tag
		fullPath = parentTag + "_" + tag
	} else {
		envVarName = tag
		secretName = tag
		fullPath = tag
	}
	if parentPath != "" {
		fullPath = parentPath + "." + fieldType.Name
	}
	return
}

// setFieldValue sets a reflect.Value field from a string, with type conversion and error reporting.
func setFieldValue(field reflect.Value, value, envVarName string) error {
	switch field.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		iv, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fmt.Errorf("failed to parse int for field '%s': %w", envVarName, err)
		}
		field.SetInt(iv)
	case reflect.Bool:
		bv, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("failed to parse bool for field '%s': %w", envVarName, err)
		}
		field.SetBool(bv)
	case reflect.Float32, reflect.Float64:
		fv, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("failed to parse float for field '%s': %w", envVarName, err)
		}
		field.SetFloat(fv)
	}
	return nil
}

// isLocalOrSecretName returns the correct name for error messages.
func isLocalOrSecretName(isLocal bool, envVarName, secretName string) string {
	if isLocal {
		return envVarName
	}
	return secretName
}

// trimQuotes removes surrounding quotes from a string, if present.
func trimQuotes(s string) string {
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return s[1 : len(s)-1]
	}
	return s
}
