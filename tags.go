package fakturaxl

import (
	"context"
	"fmt"
	"strings"
)

// AddTags adds tags to a document.
func (c *Client) AddTags(ctx context.Context, documentID DocumentID, tags []string) error {
	req := &tagRequest{
		APIToken:   c.apiToken,
		DocumentID: documentID,
		Tags:       strings.Join(tags, ","),
	}

	var resp TagResponse
	if err := c.do(ctx, endpointAddTags, req, &resp); err != nil {
		return fmt.Errorf("add tags: %w", err)
	}

	return checkResponse(resp.Code, resp.Message)
}

// RemoveTags removes tags from a document.
func (c *Client) RemoveTags(ctx context.Context, documentID DocumentID, tags []string) error {
	req := &tagRequest{
		APIToken:   c.apiToken,
		DocumentID: documentID,
		Tags:       strings.Join(tags, ","),
	}

	var resp TagResponse
	if err := c.do(ctx, endpointRemoveTags, req, &resp); err != nil {
		return fmt.Errorf("remove tags: %w", err)
	}

	return checkResponse(resp.Code, resp.Message)
}
