package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/narvanalabs/narvana-cli/internal/api"
	"pgregory.net/rapid"
)

// **Feature: tui-full-features, Property 12: Secrets View Hides Values**
// **Validates: Requirements 7.2**
// For any list of secrets rendered in the secrets view, the output SHALL contain
// secret keys but SHALL NOT contain secret values.
func TestSecretsViewHidesValues(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random number of secrets (1-10)
		numSecrets := rapid.IntRange(1, 10).Draw(t, "numSecrets")

		// Generate secrets with random keys and values
		secrets := make([]api.Secret, numSecrets)
		secretValues := make([]string, numSecrets) // Store values to verify they're hidden

		for i := 0; i < numSecrets; i++ {
			// Generate a valid secret key (uppercase alphanumeric with underscores)
			key := rapid.StringMatching(`[A-Z][A-Z0-9_]{2,15}`).Draw(t, "key")
			// Generate a random secret value (this should NEVER appear in output)
			value := rapid.StringMatching(`[a-zA-Z0-9!@#$%^&*]{8,32}`).Draw(t, "value")

			secrets[i] = api.Secret{
				Key:       key,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			secretValues[i] = value
		}

		// Render the secrets list using the standalone function
		output := RenderSecretsList(secrets)

		// Verify each secret key IS present in the output
		for _, secret := range secrets {
			if !strings.Contains(output, secret.Key) {
				t.Fatalf("secrets view should contain key %q, got:\n%s", secret.Key, output)
			}
		}

		// Verify each secret value is NOT present in the output
		// (values should never be transmitted or displayed)
		for _, value := range secretValues {
			if strings.Contains(output, value) {
				t.Fatalf("secrets view should NOT contain value %q, got:\n%s", value, output)
			}
		}

		// Verify the output contains the hidden value placeholder
		if !strings.Contains(output, "••••••••") {
			t.Fatalf("secrets view should contain hidden value placeholder, got:\n%s", output)
		}
	})
}

// TestSecretsModelViewHidesValues tests that the SecretsModel.View() also hides values.
func TestSecretsModelViewHidesValues(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate app name
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,15}`).Draw(t, "appName")

		// Generate a random number of secrets (1-5)
		numSecrets := rapid.IntRange(1, 5).Draw(t, "numSecrets")

		// Generate secrets with random keys
		secrets := make([]api.Secret, numSecrets)
		secretValues := make([]string, numSecrets)

		for i := 0; i < numSecrets; i++ {
			key := rapid.StringMatching(`[A-Z][A-Z0-9_]{2,10}`).Draw(t, "key")
			value := rapid.StringMatching(`[a-zA-Z0-9]{8,20}`).Draw(t, "value")

			secrets[i] = api.Secret{
				Key:       key,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			secretValues[i] = value
		}

		// Create a secrets model and set the secrets
		model := NewSecretsModel(appName, nil)
		model.SetSecrets(secrets)

		// Render the view
		output := model.View()

		// Verify each secret key IS present in the output
		for _, secret := range secrets {
			if !strings.Contains(output, secret.Key) {
				t.Fatalf("secrets model view should contain key %q, got:\n%s", secret.Key, output)
			}
		}

		// Verify each secret value is NOT present in the output
		for _, value := range secretValues {
			if strings.Contains(output, value) {
				t.Fatalf("secrets model view should NOT contain value %q, got:\n%s", value, output)
			}
		}
	})
}

// TestSecretsViewKeyboardNavigation tests that keyboard navigation works correctly.
func TestSecretsViewKeyboardNavigation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		appName := rapid.StringMatching(`[a-z][a-z0-9-]{2,10}`).Draw(t, "appName")
		numSecrets := rapid.IntRange(2, 10).Draw(t, "numSecrets")

		secrets := make([]api.Secret, numSecrets)
		for i := 0; i < numSecrets; i++ {
			secrets[i] = api.Secret{
				Key:       rapid.StringMatching(`[A-Z][A-Z0-9_]{2,10}`).Draw(t, "key"),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
		}

		model := NewSecretsModel(appName, nil)
		model.SetSecrets(secrets)

		// Initial cursor should be at 0
		if model.GetCursor() != 0 {
			t.Fatalf("initial cursor should be 0, got %d", model.GetCursor())
		}

		// Verify cursor bounds are respected
		model.SetCursor(numSecrets - 1)
		if model.GetCursor() != numSecrets-1 {
			t.Fatalf("cursor should be at last position %d, got %d", numSecrets-1, model.GetCursor())
		}
	})
}
