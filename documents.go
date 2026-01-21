package fakturaxl

import (
	"context"
	"fmt"
)

// CreateDocument creates a new document (invoice, proforma, etc.).
func (c *Client) CreateDocument(ctx context.Context, doc Document) (*DocumentResponse, error) {
	req := &documentRequest{
		APIToken: c.apiToken,
		Document: doc,
	}

	var resp DocumentResponse
	if err := c.do(ctx, endpointCreateDocument, req, &resp); err != nil {
		return nil, fmt.Errorf("create document: %w", err)
	}

	if err := checkResponse(resp.Code, resp.Message); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetDocument retrieves a document by its ID.
func (c *Client) GetDocument(ctx context.Context, documentID DocumentID) (*DocumentResponse, error) {
	req := &documentIDRequest{
		APIToken:   c.apiToken,
		DocumentID: documentID,
	}

	var resp DocumentResponse
	if err := c.do(ctx, endpointGetDocument, req, &resp); err != nil {
		return nil, fmt.Errorf("get document: %w", err)
	}

	if err := checkResponse(resp.Code, resp.Message); err != nil {
		return nil, err
	}

	return &resp, nil
}

// UpdateDocument updates an existing document (e.g., payment status).
func (c *Client) UpdateDocument(ctx context.Context, req UpdateDocumentRequest) error {
	internalReq := &updateDocumentRequest{
		APIToken:              c.apiToken,
		UpdateDocumentRequest: req,
	}

	var resp GenericResponse
	if err := c.do(ctx, endpointUpdateDocument, internalReq, &resp); err != nil {
		return fmt.Errorf("update document: %w", err)
	}

	return checkResponse(resp.Code, resp.Message)
}

// DeleteDocument deletes a document by its ID.
func (c *Client) DeleteDocument(ctx context.Context, documentID DocumentID) error {
	req := &documentIDRequest{
		APIToken:   c.apiToken,
		DocumentID: documentID,
	}

	var resp GenericResponse
	if err := c.do(ctx, endpointDeleteDocument, req, &resp); err != nil {
		return fmt.Errorf("delete document: %w", err)
	}

	return checkResponse(resp.Code, resp.Message)
}
