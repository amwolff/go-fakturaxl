package fakturaxl_test

import (
	"context"
	"testing"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

func TestGetInventory(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	resp, err := client.GetInventory(ctx, fakturaxl.InventoryRequest{})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}
