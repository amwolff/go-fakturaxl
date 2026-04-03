package fakturaxl

import "context"

// ListDocuments retrieves a paginated list of documents matching the supplied filter criteria.
//
// Endpoint: lista_dokumentow.php (1 request/5 seconds).
func (c *Client) ListDocuments(ctx context.Context, req *ListDocumentsRequest) (*ListDocumentsResponse, error) {
	r := *req
	r.APIToken = c.apiToken
	var resp ListDocumentsResponse
	if err := c.do(ctx, limiterListDocuments, endpointListDocuments, &r, &resp, 0); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListDepartments retrieves all business departments defined in the account.
//
// Endpoint: dokument_lista_dzialow.php (1 request/second).
func (c *Client) ListDepartments(ctx context.Context) (*ListDepartmentsResponse, error) {
	req := ListDepartmentsRequest{}
	req.APIToken = c.apiToken
	var resp ListDepartmentsResponse
	if err := c.do(ctx, limiterListDepartments, endpointListDepartments, &req, &resp, 0); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListWarehouses retrieves all warehouses defined in the account.
//
// Endpoint: lista_magazynow.php (1 request/second).
func (c *Client) ListWarehouses(ctx context.Context) (*ListWarehousesResponse, error) {
	req := ListWarehousesRequest{}
	req.APIToken = c.apiToken
	var resp ListWarehousesResponse
	if err := c.do(ctx, limiterListWarehouses, endpointListWarehouses, &req, &resp, 0); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListProducts retrieves a paginated list of products/services from the account catalog.
//
// Endpoint: lista_produktow.php (1 request/10 seconds).
func (c *Client) ListProducts(ctx context.Context, req *ListProductsRequest) (*ListProductsResponse, error) {
	r := *req
	r.APIToken = c.apiToken
	var resp ListProductsResponse
	if err := c.do(ctx, limiterListProducts, endpointListProducts, &r, &resp, 0); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListProductQuantities retrieves warehouse stock levels, optionally filtered to records changed after a given date.
//
// Endpoint: ilosc_produktow_w_magazynie.php (1 request/10 seconds).
func (c *Client) ListProductQuantities(ctx context.Context, req *ListProductQuantitiesRequest) (*ListProductQuantitiesResponse, error) {
	r := *req
	r.APIToken = c.apiToken
	var resp ListProductQuantitiesResponse
	if err := c.do(ctx, limiterListProductQtys, endpointListProductQtys, &r, &resp, 0); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListClients retrieves a paginated list of client (counterparty) records.
//
// Endpoint: lista_klientow.php (1 request/10 seconds).
func (c *Client) ListClients(ctx context.Context, req *ListClientsRequest) (*ListClientsResponse, error) {
	r := *req
	r.APIToken = c.apiToken
	var resp ListClientsResponse
	if err := c.do(ctx, limiterListClients, endpointListClients, &r, &resp, 0); err != nil {
		return nil, err
	}
	return &resp, nil
}
