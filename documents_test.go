//go:build integration

package fakturaxl_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

func testClient(t *testing.T) *fakturaxl.Client {
	t.Helper()
	token := os.Getenv("AMWOLFF_GO_FAKTURAXL_TEST_API_TOKEN")
	if token == "" {
		t.Skip("AMWOLFF_GO_FAKTURAXL_TEST_API_TOKEN not set; skipping integration test")
	}
	c, err := fakturaxl.NewClient(token)
	assert.NoError(t, err)
	return c
}

func TestGetDocument(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	// First create a document so we have a known ID to read back.
	created, err := c.CreateDocument(ctx, &fakturaxl.CreateDocumentRequest{
		DocumentType:  fakturaxl.DocumentTypeVATInvoice,
		IssueDate:     time.Now().Format("2006-01-02"),
		PaymentMethod: fakturaxl.PaymentMethodTransfer,
		Buyer: fakturaxl.Buyer{
			Name:    "Test Buyer Sp. z o.o.",
			NIP:     "5252344078",
			Address: "ul. Testowa 1",
			Postal:  "00-001",
			City:    "Warszawa",
		},
		Items: []fakturaxl.InvoiceItem{
			{
				Name:         "Usługa testowa",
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
	assert.True(t, created.DocumentID > 0)

	doc, err := c.GetDocument(ctx, &fakturaxl.GetDocumentRequest{
		DocumentID: created.DocumentID,
	})
	assert.NoError(t, err)
	assert.Equal(t, created.DocumentID, doc.DocumentID)
	assert.Equal(t, "Test Buyer Sp. z o.o.", doc.Buyer.Name)
}

func TestCreateDocument(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	resp, err := c.CreateDocument(ctx, &fakturaxl.CreateDocumentRequest{
		DocumentType:  fakturaxl.DocumentTypeVATInvoice,
		IssueDate:     time.Now().Format("2006-01-02"),
		PaymentMethod: fakturaxl.PaymentMethodCash,
		Buyer: fakturaxl.Buyer{
			Name:    "Kupujący Sp. z o.o.",
			NIP:     "5252344078",
			Address: "ul. Próbna 5",
			Postal:  "01-001",
			City:    "Kraków",
		},
		Items: []fakturaxl.InvoiceItem{
			{
				Name:         "Produkt A",
				Quantity:     2,
				Unit:         "szt",
				VATRate:      "8",
				UnitNetPrice: 50.00,
			},
			{
				Name:         "Produkt B",
				Quantity:     1,
				Unit:         "szt",
				VATRate:      "23",
				UnitNetPrice: 200.00,
			},
		},
		Notes: "Faktura integracyjna – do usunięcia",
	})
	assert.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, c.DeleteDocument(context.Background(), &fakturaxl.DeleteDocumentRequest{
			DocumentID: resp.DocumentID,
		}))
	})
	assert.True(t, resp.DocumentID > 0)
	assert.True(t, resp.DocumentNumber != "")
}

func TestCreateCorrectiveDocument(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	// Create the original invoice.
	original, err := c.CreateDocument(ctx, &fakturaxl.CreateDocumentRequest{
		DocumentType:  fakturaxl.DocumentTypeVATInvoice,
		IssueDate:     time.Now().Format("2006-01-02"),
		PaymentMethod: fakturaxl.PaymentMethodTransfer,
		Buyer: fakturaxl.Buyer{
			Name:    "Nabywca Test Sp. z o.o.",
			NIP:     "5252344078",
			Address: "ul. Testowa 10",
			Postal:  "00-100",
			City:    "Warszawa",
		},
		Items: []fakturaxl.InvoiceItem{
			{
				Name:         "Usługa oryginalna",
				Quantity:     1,
				Unit:         "szt",
				VATRate:      "23",
				UnitNetPrice: 500.00,
			},
		},
	})
	assert.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, c.DeleteDocument(context.Background(), &fakturaxl.DeleteDocumentRequest{
			DocumentID: original.DocumentID,
		}))
	})

	// Create a corrective invoice.
	corrective, err := c.CreateDocument(ctx, &fakturaxl.CreateDocumentRequest{
		DocumentType:  fakturaxl.DocumentTypeCorrectiveInvoice,
		IssueDate:     time.Now().Format("2006-01-02"),
		PaymentMethod: fakturaxl.PaymentMethodTransfer,
		Buyer: fakturaxl.Buyer{
			Name:    "Nabywca Test Sp. z o.o.",
			NIP:     "5252344078",
			Address: "ul. Testowa 10",
			Postal:  "00-100",
			City:    "Warszawa",
		},
		Correction: &fakturaxl.Correction{
			CorrectedDocumentID: original.DocumentID,
			Reason:              "Korekta ilości",
		},
		ItemsBefore: []fakturaxl.InvoiceItem{
			{
				Name:         "Usługa oryginalna",
				Quantity:     1,
				Unit:         "szt",
				VATRate:      "23",
				UnitNetPrice: 500.00,
			},
		},
		ItemsAfter: []fakturaxl.InvoiceItem{
			{
				Name:         "Usługa oryginalna",
				Quantity:     2,
				Unit:         "szt",
				VATRate:      "23",
				UnitNetPrice: 500.00,
			},
		},
	})
	assert.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, c.DeleteDocument(context.Background(), &fakturaxl.DeleteDocumentRequest{
			DocumentID: corrective.DocumentID,
		}))
	})
	assert.True(t, corrective.DocumentID > 0)
}

func TestGetPDF(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	created, err := c.CreateDocument(ctx, &fakturaxl.CreateDocumentRequest{
		DocumentType:  fakturaxl.DocumentTypeVATInvoice,
		IssueDate:     time.Now().Format("2006-01-02"),
		PaymentMethod: fakturaxl.PaymentMethodTransfer,
		Buyer: fakturaxl.Buyer{
			Name:    "PDF Test Sp. z o.o.",
			NIP:     "5252344078",
			Address: "ul. PDF 1",
			Postal:  "00-001",
			City:    "Warszawa",
		},
		Items: []fakturaxl.InvoiceItem{
			{
				Name:         "Usługa PDF",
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

	// GET variant.
	pdfResp, err := c.GetPDF(ctx, created.DocumentID)
	assert.NoError(t, err)
	assert.True(t, len(pdfResp.PDF) > 0)

	// POST variant.
	pdfResp2, err := c.GetPDFByID(ctx, &fakturaxl.GetPDFByIDRequest{
		DocumentID: created.DocumentID,
	})
	assert.NoError(t, err)
	assert.True(t, len(pdfResp2.PDF) > 0)
}

func TestSendEmail(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	created, err := c.CreateDocument(ctx, &fakturaxl.CreateDocumentRequest{
		DocumentType:  fakturaxl.DocumentTypeVATInvoice,
		IssueDate:     time.Now().Format("2006-01-02"),
		PaymentMethod: fakturaxl.PaymentMethodTransfer,
		Buyer: fakturaxl.Buyer{
			Name:    "Email Test Sp. z o.o.",
			NIP:     "5252344078",
			Address: "ul. Mailowa 1",
			Postal:  "00-001",
			City:    "Warszawa",
			Email:   "test@example.com",
		},
		Items: []fakturaxl.InvoiceItem{
			{
				Name:         "Usługa email",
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

	err = c.SendEmail(ctx, &fakturaxl.SendEmailRequest{
		DocumentID: created.DocumentID,
		AttachPDF:  true,
	})
	assert.NoError(t, err)
}

func TestDeleteDocument(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	created, err := c.CreateDocument(ctx, &fakturaxl.CreateDocumentRequest{
		DocumentType:  fakturaxl.DocumentTypeVATInvoice,
		IssueDate:     time.Now().Format("2006-01-02"),
		PaymentMethod: fakturaxl.PaymentMethodCash,
		Buyer: fakturaxl.Buyer{
			Name:    "Delete Test Sp. z o.o.",
			NIP:     "5252344078",
			Address: "ul. Kasowania 1",
			Postal:  "00-001",
			City:    "Warszawa",
		},
		Items: []fakturaxl.InvoiceItem{
			{
				Name:         "Do skasowania",
				Quantity:     1,
				Unit:         "szt",
				VATRate:      "23",
				UnitNetPrice: 10.00,
			},
		},
	})
	assert.NoError(t, err)

	err = c.DeleteDocument(ctx, &fakturaxl.DeleteDocumentRequest{
		DocumentID: created.DocumentID,
	})
	assert.NoError(t, err)

	// Attempting to read the deleted document should return a not-found error.
	_, err = c.GetDocument(ctx, &fakturaxl.GetDocumentRequest{
		DocumentID: created.DocumentID,
	})
	assert.Error(t, err)
}

func TestChangeDocumentStatus(t *testing.T) {
	c := testClient(t)
	ctx := context.Background()

	created, err := c.CreateDocument(ctx, &fakturaxl.CreateDocumentRequest{
		DocumentType:  fakturaxl.DocumentTypeVATInvoice,
		IssueDate:     time.Now().Format("2006-01-02"),
		PaymentMethod: fakturaxl.PaymentMethodTransfer,
		Buyer: fakturaxl.Buyer{
			Name:    "Status Test Sp. z o.o.",
			NIP:     "5252344078",
			Address: "ul. Statusowa 1",
			Postal:  "00-001",
			City:    "Warszawa",
		},
		Items: []fakturaxl.InvoiceItem{
			{
				Name:         "Usługa statusowa",
				Quantity:     1,
				Unit:         "szt",
				VATRate:      "23",
				UnitNetPrice: 300.00,
			},
		},
	})
	assert.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, c.DeleteDocument(context.Background(), &fakturaxl.DeleteDocumentRequest{
			DocumentID: created.DocumentID,
		}))
	})

	statusResp, err := c.ChangeDocumentStatus(ctx, &fakturaxl.ChangeStatusRequest{
		DocumentID:    created.DocumentID,
		Status:        fakturaxl.PaymentStatusPaid,
		PaymentDate:   time.Now().Format("2006-01-02"),
		PaymentMethod: fakturaxl.PaymentMethodTransfer,
	})
	assert.NoError(t, err)
	assert.Equal(t, fakturaxl.PaymentStatusPaid, statusResp.Status)
}
