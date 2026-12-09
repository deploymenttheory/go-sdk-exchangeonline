package exchangeonline_test

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-exchangeonline/exchangeonline"
	"github.com/deploymenttheory/go-sdk-exchangeonline/exchangeonline/auth"
)

type exampleProvider struct{}

func (exampleProvider) AcquireToken(context.Context, auth.TokenRequest) (auth.Token, error) {
	return auth.Token{}, auth.ErrInvalidToken
}

func ExampleNewClient() {
	client, err := exchangeonline.NewClient(&exchangeonline.AuthConfig{
		Binding: auth.Binding{
			TenantID: "test-tenant", IdentityID: "test-app",
			Cloud: "worldwide", Mode: auth.Application,
		},
		Provider: exampleProvider{},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	info, err := client.SessionInfo()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(info.Cloud, info.Mode)
	// Output: worldwide application
}
