package secrets

import (
	"context"
	"strings"
	"sync"

	"github.com/1password/onepassword-sdk-go"
)

const (
	integrationName    = "agent-secrets"
	integrationVersion = "v0.1.0"
)

type OnePassword struct {
	loadToken func() (string, error)
	mu        sync.Mutex
	client    *onepassword.Client
}

func NewOnePassword(loadToken func() (string, error)) *OnePassword {
	return &OnePassword{loadToken: loadToken}
}

func (o *OnePassword) Resolve(ctx context.Context, reference string) (string, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.client == nil {
		token, err := o.loadToken()
		if err != nil {
			return "", err
		}
		client, err := onepassword.NewClient(ctx,
			onepassword.WithServiceAccountToken(strings.TrimSpace(token)),
			onepassword.WithIntegrationInfo(integrationName, integrationVersion),
		)
		if err != nil {
			return "", err
		}
		o.client = client
	}
	return o.client.Secrets().Resolve(ctx, reference)
}
