// Package gives access to global environment variables used by all services.
package env

import (
	context "context"
	fmt "fmt"
	"os"
	strings "strings"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"google.golang.org/api/option"
)

type Environment string

const (
	Test        Environment = "test"
	Development             = "dev"
	QA                      = "qa"
	Stage                   = "stg"
	Production              = "prod"
	Local                   = "local"
)

const DefaultEnvironment = Local

// projectID should be set to your GCP project ID
var projectID string

// Optionally set credentials file path for local dev/testing
var credentialsFile string

// getEnvFunc is a package-level variable for mocking in tests.
var getEnvFunc = getEnvImpl

func getEnvImpl() Environment {
	// 1. Check OS environment variable first
	if env := os.Getenv("ENV"); env != "" {
		return Environment(env)
	}
	// 2. Then try Secret Manager (if projectID is set)
	ctx := context.Background()
	if projectID != "" {
		val, err := getSecretImpl(ctx, "ENV")
		if err == nil && val != "" {
			return Environment(strings.ToLower(strings.TrimSpace(val)))
		}
	}
	// 3. Fallback to default
	return DefaultEnvironment
}

// SetProjectID sets the GCP project ID for secret manager access.
func SetProjectID(id string) {
	projectID = id
}

// SetCredentialsFile sets the path to the GCP credentials file (optional).
func SetCredentialsFile(path string) {
	credentialsFile = path
}

// getSecret fetches a secret value from Google Secret Manager.
var getSecret = getSecretImpl

func getSecretImpl(ctx context.Context, secretName string) (string, error) {
	var client *secretmanager.Client
	var err error
	if credentialsFile != "" {
		client, err = secretmanager.NewClient(ctx, option.WithCredentialsFile(credentialsFile))
	} else {
		client, err = secretmanager.NewClient(ctx)
	}
	if err != nil {
		return "", fmt.Errorf("failed to create secretmanager client: %w", err)
	}
	defer client.Close()

	accessRequest := &secretmanagerpb.AccessSecretVersionRequest{
		Name: fmt.Sprintf("projects/%s/secrets/%s/versions/latest", projectID, secretName),
	}
	result, err := client.AccessSecretVersion(ctx, accessRequest)
	if err != nil {
		return "", fmt.Errorf("failed to access secret version: %w", err)
	}
	return string(result.Payload.Data), nil
}

// Set is now a no-op for compatibility.
func Set(newEnv string) {}

// Get returns the environment from Google Secret Manager, or DefaultEnvironment if not found.
func Get() Environment {
	return getEnvFunc()
}

// Is returns whether the current environment is one of any of the given environments.
func Is(env ...Environment) bool {
	currentEnv := Get()
	for _, e := range env {
		if e == currentEnv {
			return true
		}
	}
	return false
}

// IsDev returns true if it is dev environment.
func IsDev() bool {
	return Get() == Development
}

// IsTest returns true if it is test environment.
func IsTest() bool {
	return Get() == Test
}

// IsStg returns true if it is staging environment.
func IsStg() bool {
	return Get() == Stage
}

// IsProd returns true if it is prod environment.
func IsProd() bool {
	return Get() == Production
}

func IsQA() bool {
	return Get() == QA
}
