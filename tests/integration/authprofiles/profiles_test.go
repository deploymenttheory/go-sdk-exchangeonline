package authprofiles_test

import (
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-exchangeonline/exchangeonline"
	"github.com/deploymenttheory/go-sdk-exchangeonline/tests/integration/authprofiles"
)

func TestProfileRegistry(t *testing.T) {
	name := t.TempDir()
	want := &exchangeonline.Client{}
	calls := 0
	factory := func() (*exchangeonline.Client, error) {
		calls++
		return want, nil
	}
	authprofiles.Register(name, factory)
	if calls != 0 {
		t.Fatal("registration called the factory")
	}
	if got, err := authprofiles.Client(name); got != want || err != nil || calls != 1 {
		t.Fatalf("lookup = %p, %v, %d calls", got, err, calls)
	}
	if _, err := authprofiles.Client("no-such-profile"); !errors.Is(err, authprofiles.ErrUnknownProfile) {
		t.Fatalf("unknown profile error = %v", err)
	}
	t.Setenv("EXO_TENANT_ID", "")
	_, directErr := exchangeonline.NewClientFromEnv()
	_, defaultErr := authprofiles.Client("")
	var defaultConfig, directConfig *exchangeonline.ConfigError
	if !errors.As(directErr, &directConfig) || !errors.As(defaultErr, &defaultConfig) ||
		*defaultConfig != *directConfig {
		t.Fatalf("fallback error = %v, want %v", defaultErr, directErr)
	}
	for label, register := range map[string]func(){
		"duplicate":   func() { authprofiles.Register(name, factory) },
		"empty name":  func() { authprofiles.Register("", factory) },
		"nil factory": func() { authprofiles.Register("bad", nil) },
	} {
		t.Run(label, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("invalid registration did not panic")
				}
			}()
			register()
		})
	}
}
