//go:build integration

package fakturaxl_test

import (
	"context"
	"testing"
	"time"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

func createTestDocument(t *testing.T, c *fakturaxl.Client) int64 {
	t.Helper()
	ctx := context.Background()
	resp, err := c.CreateDocument(ctx, &fakturaxl.CreateDocumentRequest{
		DocumentType:  fakturaxl.DocumentTypeVATInvoice,
		IssueDate:     time.Now().Format("2006-01-02"),
		PaymentMethod: fakturaxl.PaymentMethodTransfer,
		Buyer: fakturaxl.Buyer{
			Name:    "Tag Test Sp. z o.o.",
			NIP:     "5252344078",
			Address: "ul. Tagowa 1",
			Postal:  "00-001",
			City:    "Warszawa",
		},
		Items: []fakturaxl.InvoiceItem{
			{
				Name:         "Usługa tagów",
				Quantity:     1,
				Unit:         "szt",
				VATRate:      "23",
				UnitNetPrice: 100.00,
			},
		},
	})
	assert.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, c.DeleteDocument(context.Background(), &fakturaxl.DeleteDocumentRequest{
			DocumentID: resp.DocumentID,
		}))
	})
	return resp.DocumentID
}

func TestAddTags(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	docID := createTestDocument(t, c)

	err := c.AddTags(ctx, &fakturaxl.AddTagsRequest{
		DocumentID: docID,
		Tags:       []string{"integracja", "test"},
	})
	assert.NoError(t, err)

	// Verify the tags are present on the document.
	doc, err := c.GetDocument(ctx, &fakturaxl.GetDocumentRequest{
		DocumentID: docID,
	})
	assert.NoError(t, err)

	tagSet := make(map[string]bool, len(doc.Tags))
	for _, tag := range doc.Tags {
		tagSet[tag] = true
	}
	assert.True(t, tagSet["integracja"])
	assert.True(t, tagSet["test"])
}

func TestRemoveTags(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	docID := createTestDocument(t, c)

	// Add then remove.
	err := c.AddTags(ctx, &fakturaxl.AddTagsRequest{
		DocumentID: docID,
		Tags:       []string{"do-usuniecia", "zostaje"},
	})
	assert.NoError(t, err)

	err = c.RemoveTags(ctx, &fakturaxl.RemoveTagsRequest{
		DocumentID: docID,
		Tags:       []string{"do-usuniecia"},
	})
	assert.NoError(t, err)

	doc, err := c.GetDocument(ctx, &fakturaxl.GetDocumentRequest{
		DocumentID: docID,
	})
	assert.NoError(t, err)

	for _, tag := range doc.Tags {
		assert.True(t, tag != "do-usuniecia")
	}
}

func TestAddAndRemoveMultipleTags(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	docID := createTestDocument(t, c)

	tags := []string{"tag1", "tag2", "tag3"}
	err := c.AddTags(ctx, &fakturaxl.AddTagsRequest{
		DocumentID: docID,
		Tags:       tags,
	})
	assert.NoError(t, err)

	err = c.RemoveTags(ctx, &fakturaxl.RemoveTagsRequest{
		DocumentID: docID,
		Tags:       tags,
	})
	assert.NoError(t, err)
}
