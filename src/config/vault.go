package config

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/vault-client-go"

	"github.com/hashicorp/vault-client-go/schema"
)

func ConnectVault(vaultHost, vaultPort, vaultUser, vaultPassword string) (*vault.Client, error) {
	client, err := vault.New(
		vault.WithAddress(fmt.Sprintf("%s:%s", vaultHost, vaultPort)),
		vault.WithRequestTimeout(30*time.Second),
		vault.WithTLS(vault.TLSConfiguration{
			InsecureSkipVerify: true, // Insecure TLS (skip certificate verification)
		}),
	)

	if err != nil {
		return nil, err
	}

	ctx := context.Background()

	resp, err := client.Auth.UserpassLogin(
		ctx,
		vaultUser,
		schema.UserpassLoginRequest{
			Password: vaultPassword,
		},
		vault.WithMountPath("userpass"),
	)

	if err != nil {
		return nil, err
	}

	client.SetToken(resp.Auth.ClientToken)

	return client, nil
}
