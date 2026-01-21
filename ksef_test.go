package fakturaxl_test

import (
	"context"
	"testing"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

func TestKSeFNonExistentDocument(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	err := client.SubmitToKSeF(ctx, fakturaxl.DocumentID("99999999999"))
	assert.Error(t, err)
	assert.True(t, fakturaxl.IsNotFound(err))
}
