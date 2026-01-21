package fakturaxl

import (
	"context"
	"fmt"
)

// ListDocuments retrieves a list of documents with optional filtering.
func (c *Client) ListDocuments(ctx context.Context, filter ListDocumentsRequest) (*ListDocumentsResponse, error) {
	req := &listDocumentsRequest{
		APIToken:             c.apiToken,
		ListDocumentsRequest: filter,
	}

	var resp ListDocumentsResponse
	if err := c.do(ctx, endpointListDocuments, req, &resp); err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}

	if err := checkResponse(resp.Code, resp.Message); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ListClients retrieves a list of clients with optional filtering.
func (c *Client) ListClients(ctx context.Context, filter ListClientsRequest) (*ListClientsResponse, error) {
	req := &listClientsRequest{
		APIToken:           c.apiToken,
		ListClientsRequest: filter,
	}

	var resp ListClientsResponse
	if err := c.do(ctx, endpointListClients, req, &resp); err != nil {
		return nil, fmt.Errorf("list clients: %w", err)
	}

	if err := checkResponse(resp.Code, resp.Message); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ListProducts retrieves a list of products with optional filtering.
func (c *Client) ListProducts(ctx context.Context, filter ListProductsRequest) (*ListProductsResponse, error) {
	req := &listProductsRequest{
		APIToken:            c.apiToken,
		ListProductsRequest: filter,
	}

	var resp ListProductsResponse
	if err := c.do(ctx, endpointListProducts, req, &resp); err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}

	if err := checkResponse(resp.Code, resp.Message); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ListDepartments retrieves a list of company departments.
func (c *Client) ListDepartments(ctx context.Context) (*ListDepartmentsResponse, error) {
	req := &apiTokenRequest{
		APIToken: c.apiToken,
	}

	var resp ListDepartmentsResponse
	if err := c.do(ctx, endpointListDepartments, req, &resp); err != nil {
		return nil, fmt.Errorf("list departments: %w", err)
	}

	if err := checkResponse(resp.Code, resp.Message); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ListWarehouses retrieves a list of warehouses.
func (c *Client) ListWarehouses(ctx context.Context) (*ListWarehousesResponse, error) {
	req := &apiTokenRequest{
		APIToken: c.apiToken,
	}

	var resp ListWarehousesResponse
	if err := c.do(ctx, endpointListWarehouses, req, &resp); err != nil {
		return nil, fmt.Errorf("list warehouses: %w", err)
	}

	if err := checkResponse(resp.Code, resp.Message); err != nil {
		return nil, err
	}

	return &resp, nil
}
