package fakturaxl_test

import (
	"context"
	"testing"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

func TestGetPDF(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	docID := createTestDocument(ctx, t, client)

	pdfData, err := client.GetPDF(ctx, docID)
	assert.NoError(t, err)

	// Verify it's a valid PDF (must have at least the header)
	assert.True(t, len(pdfData) >= 4)
	assert.Equal(t, "%PDF", string(pdfData[:4]))
}

func TestGetPDFURL(t *testing.T) {
	client := fakturaxl.New("test-token")
	docCode := fakturaxl.DocumentCode("abc123")

	viewURL := client.GetPDFURL(docCode, fakturaxl.PDFModeView)
	assert.Equal(t, "https://program.fakturaxl.pl/api/pdf.php?k=abc123&pdf=1", viewURL)

	downloadURL := client.GetPDFURL(docCode, fakturaxl.PDFModeDownload)
	assert.Equal(t, "https://program.fakturaxl.pl/api/pdf.php?k=abc123&pdf=2", downloadURL)
}

func TestGetPDFNonExistentDocument(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	_, err := client.GetPDF(ctx, fakturaxl.DocumentID("99999999999"))
	assert.Error(t, err)
	assert.True(t, fakturaxl.IsNotFound(err))
}
