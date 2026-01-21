package fakturaxl_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

const testAPIKeyEnv = "AMWOLFF_GO-FAKTURAXL_TEST_API_KEY" //nolint:gosec // This is an env var name, not a credential

// testTimeout is the default timeout for all tests.
const testTimeout = 60 * time.Second

func getTestClient(t *testing.T) *fakturaxl.Client {
	t.Helper()

	apiKey := os.Getenv(testAPIKeyEnv)
	if apiKey == "" {
		t.Skipf("skipping test: %s not set", testAPIKeyEnv)
	}

	return fakturaxl.New(apiKey)
}

// createTestDocument creates a test document and returns its ID.
// The document is automatically deleted when the test completes.
func createTestDocument(ctx context.Context, t *testing.T, client *fakturaxl.Client) fakturaxl.DocumentID {
	t.Helper()

	doc := fakturaxl.Document{
		DocumentType:  fakturaxl.DocumentTypeVATInvoice,
		IssueDate:     time.Now().Format("2006-01-02"),
		SaleDate:      time.Now().Format("2006-01-02"),
		Currency:      "PLN",
		PaymentMethod: fakturaxl.PaymentMethodTransfer,
		Language:      fakturaxl.LanguagePolish,
		Buyer: &fakturaxl.Buyer{
			Type:       fakturaxl.ClientTypeIndividual,
			FirstName:  "Test",
			LastName:   "User",
			Street:     "ul. Testowa 1",
			PostalCode: "00-001",
			City:       "Warszawa",
			Country:    "PL",
			Email:      "test@example.test",
		},
		LineItems: []fakturaxl.LineItem{
			{
				Name:       "Test Item",
				Quantity:   fakturaxl.QuantityFromInt(1),
				Unit:       "szt.",
				VAT:        fakturaxl.VATRate23,
				GrossValue: fakturaxl.Grosze(12300),
			},
		},
	}

	resp, err := client.CreateDocument(ctx, doc)
	if err != nil {
		if fakturaxl.IsPackageLimitReached(err) {
			t.Skip("skipping test: account package limit reached")
		}
		t.Fatalf("failed to create test document: %v", err)
	}

	// Register cleanup to delete the document when test completes
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), testTimeout)
		defer cancel()
		if err := client.DeleteDocument(cleanupCtx, resp.DocumentID); err != nil {
			t.Logf("Warning: failed to cleanup document %s: %v", resp.DocumentID, err)
		}
	})

	return resp.DocumentID
}

func TestClientCreation(t *testing.T) {
	client := fakturaxl.New("test-token")
	assert.NotNil(t, client)
}

func TestClientWithBaseURL(t *testing.T) {
	client := fakturaxl.New("test-token",
		fakturaxl.WithBaseURL("https://custom.example.com/api"),
	)
	assert.NotNil(t, client)
}

func TestInvalidToken(t *testing.T) {
	client := fakturaxl.New("invalid-token")

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	_, err := client.ListDocuments(ctx, fakturaxl.ListDocumentsRequest{})
	assert.Error(t, err)
	assert.True(t, fakturaxl.IsInvalidToken(err))
}
