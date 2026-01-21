package fakturaxl_test

import (
	"context"
	"testing"

	"github.com/zeebo/assert"

	"github.com/amwolff/go-fakturaxl"
)

// The API does not return tags in responses, so we can only verify operations succeed.
func TestAddAndRemoveTags(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	docID := createTestDocument(ctx, t, client)

	err := client.AddTags(ctx, docID, []string{"test-tag", "important", "automated"})
	assert.NoError(t, err)

	err = client.RemoveTags(ctx, docID, []string{"test-tag"})
	assert.NoError(t, err)

	err = client.RemoveTags(ctx, docID, []string{"important", "automated"})
	assert.NoError(t, err)
}

func TestAddTagsToNonExistentDocument(t *testing.T) {
	client := getTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	err := client.AddTags(ctx, fakturaxl.DocumentID("99999999999"), []string{"tag1"})
	assert.Error(t, err)
	_, isAPIErr := fakturaxl.IsAPIError(err)
	assert.True(t, isAPIErr)
}
