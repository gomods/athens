package azureblob

import (
	"context"
	"fmt"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-storage-blob-go/azblob"
	"github.com/gomods/athens/pkg/errors"
)

// defaultCredentialScope is the scope DefaultAzureCredential uses for Azure
// Blob when none is configured. An explicit scope keeps working for both the
// managed identity path and this one.
const defaultCredentialScope = "https://storage.azure.com/.default" //nolint:gosec // G101: public Azure Storage OAuth scope, not a credential

// tokenCredential is the part of an Azure credential that can mint a token.
// *azidentity.ManagedIdentityCredential and *azidentity.DefaultAzureCredential
// both implement it.
type tokenCredential interface {
	GetToken(ctx context.Context, opts policy.TokenRequestOptions) (azcore.AccessToken, error)
}

// newTokenCredentialFunc builds the credential used when no account key is set.
// Tests replace it so they can check which credential a configuration selects
// without contacting Azure.
var newTokenCredentialFunc = defaultTokenCredential

func defaultTokenCredential(managedIdentityResourceID string) (tokenCredential, error) {
	if managedIdentityResourceID != "" {
		return azidentity.NewManagedIdentityCredential(&azidentity.ManagedIdentityCredentialOptions{
			ID: azidentity.ResourceID(managedIdentityResourceID),
		})
	}
	// Neither an account key nor a managed identity is configured. DefaultAzureCredential
	// covers workload identity (AZURE_FEDERATED_TOKEN_FILE), managed identity through IMDS,
	// environment credentials, and a local `az login`.
	return azidentity.NewDefaultAzureCredential(nil)
}

// NewRefreshingTokenCredential authenticates with the configured credential and
// refreshes its token shortly before it expires. A managed identity resource id
// selects that identity. Without one, DefaultAzureCredential is used, which is
// how workload identity (AZURE_FEDERATED_TOKEN_FILE) authenticates. An empty
// scope uses https://storage.azure.com/.default.
func NewRefreshingTokenCredential(managedIdentityResourceID, credScope string) (azblob.Credential, error) {
	const op errors.Op = "azureblob.NewRefreshingTokenCredential"
	cred, err := newTokenCredentialFunc(managedIdentityResourceID)
	if err != nil {
		return nil, errors.E(op, err)
	}
	scope := credentialScope(credScope)
	token, err := cred.GetToken(context.Background(), policy.TokenRequestOptions{
		Scopes: []string{scope},
	})
	if err != nil {
		return nil, errors.E(op, err)
	}
	return azblob.NewTokenCredential(token.Token, func(tc azblob.TokenCredential) time.Duration {
		fmt.Printf("refreshing token started at: %s", time.Now())
		refreshedToken, err := cred.GetToken(context.Background(), policy.TokenRequestOptions{
			Scopes: []string{scope},
		})
		if err != nil {
			fmt.Printf("error getting token: %s during token refresh process", err)
			// token refresh may fail due to transient errors, so we return a non-zero duration
			// to retry the token refresh after a short delay
			return time.Minute
		}
		tc.SetToken(refreshedToken.Token)

		refreshDuration := time.Until(refreshedToken.ExpiresOn.Add(-TokenRefreshTolerance))
		fmt.Printf("refresh duration: %s", refreshDuration)
		return refreshDuration
	}), nil
}

func credentialScope(credScope string) string {
	if credScope == "" {
		return defaultCredentialScope
	}
	return credScope
}
