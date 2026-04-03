//go:build integration

package fakturaxl_test

import (
	"context"
	"testing"
	"time"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

func TestListDocuments(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	resp, err := c.ListDocuments(ctx, &fakturaxl.ListDocumentsRequest{
		Page:    1,
		PerPage: 10,
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestListDocumentsWithDateFilter(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	// Create a document so there is at least one result.
	created, err := c.CreateDocument(ctx, &fakturaxl.CreateDocumentRequest{
		DocumentType:  fakturaxl.DocumentTypeVATInvoice,
		IssueDate:     time.Now().Format("2006-01-02"),
		PaymentMethod: fakturaxl.PaymentMethodTransfer,
		Buyer: fakturaxl.Buyer{
			Name:    "List Filter Test Sp. z o.o.",
			NIP:     "5252344078",
			Address: "ul. Listowa 1",
			Postal:  "00-001",
			City:    "Warszawa",
		},
		Items: []fakturaxl.InvoiceItem{
			{
				Name:         "Usługa listowa",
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
			DocumentID: created.DocumentID,
		}))
	})

	today := time.Now().Format("2006-01-02")
	resp, err := c.ListDocuments(ctx, &fakturaxl.ListDocumentsRequest{
		DateFrom: today,
		DateTo:   today,
		Page:     1,
		PerPage:  50,
	})
	assert.NoError(t, err)
	assert.True(t, len(resp.Documents) > 0)

	found := false
	for _, d := range resp.Documents {
		if d.DocumentID == created.DocumentID {
			found = true
			break
		}
	}
	assert.True(t, found)
}

func TestListDepartments(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	resp, err := c.ListDepartments(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestListWarehouses(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	resp, err := c.ListWarehouses(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestListProducts(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	resp, err := c.ListProducts(ctx, &fakturaxl.ListProductsRequest{
		Page:    1,
		PerPage: 10,
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestListProductQuantities(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	resp, err := c.ListProductQuantities(ctx, &fakturaxl.ListProductQuantitiesRequest{
		Page:    1,
		PerPage: 10,
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestListClients(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	resp, err := c.ListClients(ctx, &fakturaxl.ListClientsRequest{
		Page:    1,
		PerPage: 10,
	})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}
