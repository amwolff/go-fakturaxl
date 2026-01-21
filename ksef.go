package fakturaxl

import (
	"context"
	"fmt"
)

// SubmitToKSeF submits a document to the Polish e-invoice system (KSeF).
func (c *Client) SubmitToKSeF(ctx context.Context, documentID DocumentID) error {
	req := &documentIDRequest{
		APIToken:   c.apiToken,
		DocumentID: documentID,
	}

	var resp KSeFResponse
	if err := c.do(ctx, endpointKSeFSubmit, req, &resp); err != nil {
		return fmt.Errorf("submit to KSeF: %w", err)
	}

	return checkResponse(resp.Code, resp.Message)
}

// GetKSeFNumber retrieves the KSeF number for a submitted document.
func (c *Client) GetKSeFNumber(ctx context.Context, documentID DocumentID) (*KSeFResponse, error) {
	req := &documentIDRequest{
		APIToken:   c.apiToken,
		DocumentID: documentID,
	}

	var resp KSeFResponse
	if err := c.do(ctx, endpointKSeFGetNumber, req, &resp); err != nil {
		return nil, fmt.Errorf("get KSeF number: %w", err)
	}

	if err := checkResponse(resp.Code, resp.Message); err != nil {
		return nil, err
	}

	return &resp, nil
}
