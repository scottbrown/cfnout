package main

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/config"
)

func TestStackReturnsMissingProfileError(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")

	previous := env
	t.Cleanup(func() { env = previous })
	env = CliEnv{AWSProfile: "missing-profile", AWSRegion: "us-east-1", StackName: "test-stack"}

	_, err := stack()
	var missing config.SharedConfigProfileNotExistError
	if !errors.As(err, &missing) || missing.Profile != env.AWSProfile {
		t.Fatalf("stack() error = %v, want missing profile %q", err, env.AWSProfile)
	}
}
