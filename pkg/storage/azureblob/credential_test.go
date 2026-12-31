package azureblob

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/gomods/athens/pkg/config"
)

type stubTokenCredential struct {
	name  string
	token string
	err   error
}

func (s stubTokenCredential) GetToken(context.Context, policy.TokenRequestOptions) (azcore.AccessToken, error) {
	if s.err != nil {
		return azcore.AccessToken{}, s.err
	}
	return azcore.AccessToken{
		Token:     s.token,
		ExpiresOn: time.Now().Add(time.Hour),
	}, nil
}

func withStubCredential(t *testing.T, cred tokenCredential) *string {
	t.Helper()
	selected := ""
	original := newTokenCredentialFunc
	newTokenCredentialFunc = func(managedIdentityResourceID string) (tokenCredential, error) {
		selected = managedIdentityResourceID
		if cred == nil {
			return nil, errors.New("no credential")
		}
		return cred, nil
	}
	t.Cleanup(func() { newTokenCredentialFunc = original })
	return &selected
}

func TestCredentialScopeDefaultsToStorage(t *testing.T) {
	if got := credentialScope(""); got != defaultCredentialScope {
		t.Fatalf("credentialScope() = %q, want %q", got, defaultCredentialScope)
	}
	if got := credentialScope("https://custom.example/.default"); got != "https://custom.example/.default" {
		t.Fatalf("credentialScope() = %q, want the configured scope", got)
	}
}

func TestNewUsesDefaultCredentialWithoutAccountKeyOrManagedIdentity(t *testing.T) {
	selected := withStubCredential(t, stubTokenCredential{token: "workload-token"})

	storage, err := New(&config.AzureBlobConfig{
		AccountName:   "account",
		ContainerName: "modules",
	}, time.Second)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if storage == nil || storage.client == nil || storage.client.containerURL == nil {
		t.Fatal("New() did not build a blob client")
	}
	if *selected != "" {
		t.Fatalf("managed identity resource id = %q, want none so DefaultAzureCredential is used", *selected)
	}
}

func TestNewKeepsManagedIdentityCredential(t *testing.T) {
	selected := withStubCredential(t, stubTokenCredential{token: "msi-token"})

	_, err := New(&config.AzureBlobConfig{
		AccountName:               "account",
		ContainerName:             "modules",
		ManagedIdentityResourceID: "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/id",
		CredentialScope:           "https://storage.azure.com/.default",
	}, time.Second)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if *selected == "" {
		t.Fatal("managed identity resource id was not passed to the credential")
	}
}

func TestNewPrefersManagedIdentityWhenAccountKeyIsAlsoSet(t *testing.T) {
	resourceID := "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/id"
	selected := withStubCredential(t, stubTokenCredential{token: "msi-token"})

	_, err := New(&config.AzureBlobConfig{
		AccountName:               "account",
		AccountKey:                "a2V5",
		ContainerName:             "modules",
		ManagedIdentityResourceID: resourceID,
	}, time.Second)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if *selected != resourceID {
		t.Fatalf("credential resource id = %q, want the managed identity", *selected)
	}
}

func TestNewKeepsSharedKeyCredential(t *testing.T) {
	selected := withStubCredential(t, nil)

	storage, err := New(&config.AzureBlobConfig{
		AccountName:   "account",
		AccountKey:    "a2V5", // "key"; a shared key is base64
		ContainerName: "modules",
	}, time.Second)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if storage.client == nil || storage.client.containerURL == nil {
		t.Fatal("New() did not build a blob client")
	}
	if *selected != "" {
		t.Fatal("shared key authentication asked for a token credential")
	}
}

func TestNewBlobStoreClientUsesDefaultScope(t *testing.T) {
	withStubCredential(t, stubTokenCredential{token: "workload-token"})
	accountURL, err := url.Parse("https://account.blob.core.windows.net")
	if err != nil {
		t.Fatal(err)
	}

	client, err := newBlobStoreClient(accountURL, "account", "", "", "", "modules")
	if err != nil {
		t.Fatalf("newBlobStoreClient() error = %v", err)
	}
	if client.containerURL == nil {
		t.Fatal("newBlobStoreClient() did not build a container URL")
	}
}

func TestNewRefreshingTokenCredentialReportsTokenErrors(t *testing.T) {
	withStubCredential(t, stubTokenCredential{err: errors.New("token unavailable")})

	_, err := NewRefreshingTokenCredential("", "")
	if err == nil {
		t.Fatal("NewRefreshingTokenCredential() error = nil, want token error")
	}
}
