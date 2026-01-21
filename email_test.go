package fakturaxl_test

import (
	"context"
	"testing"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

func TestSendInvoiceToNonExistentDocument(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	req := fakturaxl.SendEmailRequest{
		DocumentID: fakturaxl.DocumentID("99999999999"),
		Email:      "test@example.test",
	}
	err := client.SendInvoiceByEmail(ctx, req)
	assert.Error(t, err)
	assert.True(t, fakturaxl.IsNotFound(err))
}
