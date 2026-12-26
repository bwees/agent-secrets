// Package onepassword reads secrets with a 1Password service account.
package onepassword

import (
	"context"
	"strings"

	sdk "github.com/1password/onepassword-sdk-go"
)

const (
	integrationName    = "agent-secrets"
	integrationVersion = "v0.1.0"
)

type Client struct {
	loadToken func() (string, error)
	sdk       *sdk.Client
}

func New(loadToken func() (string, error)) *Client {
	return &Client{loadToken: loadToken}
}

func (c *Client) Resolve(ctx context.Context, reference string) (string, error) {
	if c.sdk == nil {
		token, err := c.loadToken()
		if err != nil {
			return "", err
		}
		client, err := sdk.NewClient(ctx,
			sdk.WithServiceAccountToken(strings.TrimSpace(token)),
			sdk.WithIntegrationInfo(integrationName, integrationVersion),
		)
		if err != nil {
			return "", err
		}
		c.sdk = client
	}
	return c.sdk.Secrets().Resolve(ctx, reference)
}
