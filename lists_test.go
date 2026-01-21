package fakturaxl_test

import (
	"context"
	"testing"
	"time"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

func TestListDocuments(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	// Create a document first
	docID := createTestDocument(ctx, t, client)

	// List documents for today (the document we just created should be there)
	today := time.Now().Format("2006-01-02")
	resp, err := client.ListDocuments(ctx, fakturaxl.ListDocumentsRequest{
		DateFrom: today,
		DateTo:   today,
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)

	// Verify our document appears in the list
	found := false
	for _, doc := range resp.Documents {
		if doc.ID == string(docID) {
			found = true
			break
		}
	}
	assert.True(t, found)
}

func TestListDocumentsWithLimit(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	// Use a 7-day date range with limit
	filter := fakturaxl.ListDocumentsRequest{
		DateFrom: time.Now().AddDate(0, 0, -7).Format("2006-01-02"),
		DateTo:   time.Now().Format("2006-01-02"),
		Limit:    10,
	}

	resp, err := client.ListDocuments(ctx, filter)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, len(resp.Documents) <= 10)
}

func TestListClients(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	resp, err := client.ListClients(ctx, fakturaxl.ListClientsRequest{})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestListProducts(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	resp, err := client.ListProducts(ctx, fakturaxl.ListProductsRequest{})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestListDepartments(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	resp, err := client.ListDepartments(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestListWarehouses(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	resp, err := client.ListWarehouses(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}
