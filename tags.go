package fakturaxl

import "context"

// AddTags attaches one or more tags to an existing document.
//
// Endpoint: tagi_dodawanie.php (1 request/second).
func (c *Client) AddTags(ctx context.Context, req *AddTagsRequest) error {
	r := *req
	r.APIToken = c.apiToken
	return c.do(ctx, limiterAddTags, endpointAddTags, &r, nil, CodeTagsAdded)
}

// RemoveTags detaches one or more tags from an existing document.
//
// Endpoint: tagi_kasowanie.php (1 request/second).
func (c *Client) RemoveTags(ctx context.Context, req *RemoveTagsRequest) error {
	r := *req
	r.APIToken = c.apiToken
	return c.do(ctx, limiterRemoveTags, endpointRemoveTags, &r, nil, CodeTagsRemoved)
}
