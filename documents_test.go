package fakturaxl_test

import (
	"context"
	"testing"
	"time"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

func TestCreateAndGetDocument(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	// Create document (cleanup is handled by createTestDocument)
	docID := createTestDocument(ctx, t, client)

	// Verify document exists by getting it
	resp, err := client.GetDocument(ctx, docID)
	assert.NoError(t, err)
	assert.Equal(t, docID, resp.DocumentID)
}

func TestCreateAndDeleteDocument(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	// Create document directly (not using createTestDocument to control cleanup)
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

	createResp, err := client.CreateDocument(ctx, doc)
	if err != nil {
		if fakturaxl.IsPackageLimitReached(err) {
			t.Skip("skipping test: account package limit reached")
		}
		t.Fatalf("failed to create test document: %v", err)
	}
	docID := createResp.DocumentID

	// Verify document exists
	getResp, err := client.GetDocument(ctx, docID)
	assert.NoError(t, err)
	assert.Equal(t, docID, getResp.DocumentID)

	// Delete document
	err = client.DeleteDocument(ctx, docID)
	assert.NoError(t, err)

	// Verify document is gone
	_, err = client.GetDocument(ctx, docID)
	assert.Error(t, err)
	assert.True(t, fakturaxl.IsNotFound(err))
}

func TestUpdateDocument(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	docID := createTestDocument(ctx, t, client)

	// Verify initial state - should be unpaid
	beforeResp, err := client.GetDocument(ctx, docID)
	assert.NoError(t, err)
	assert.Equal(t, "nieopłacona", beforeResp.PaymentStatus)

	// Update payment status to partial
	err = client.UpdateDocument(ctx, fakturaxl.UpdateDocumentRequest{
		DocumentID:    docID,
		PaymentStatus: fakturaxl.PaymentStatusPartial,
		PaidAmount:    fakturaxl.Grosze(5000),
	})
	assert.NoError(t, err)

	// Verify update is reflected
	afterResp, err := client.GetDocument(ctx, docID)
	assert.NoError(t, err)
	assert.Equal(t, "częściowo opłacona", afterResp.PaymentStatus)
}

func TestGetNonExistentDocument(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	_, err := client.GetDocument(ctx, fakturaxl.DocumentID("99999999999"))
	assert.Error(t, err)
	assert.True(t, fakturaxl.IsNotFound(err))
}
