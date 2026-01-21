package fakturaxl

import (
	"context"
	"fmt"
)

// GetInventory retrieves inventory quantities for products.
func (c *Client) GetInventory(ctx context.Context, filter InventoryRequest) (*InventoryResponse, error) {
	req := &inventoryRequest{
		APIToken:         c.apiToken,
		InventoryRequest: filter,
	}

	var resp InventoryResponse
	if err := c.do(ctx, endpointGetInventory, req, &resp); err != nil {
		return nil, fmt.Errorf("get inventory: %w", err)
	}

	if err := checkResponse(resp.Code, resp.Message); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetProductInventory retrieves inventory for a specific product.
func (c *Client) GetProductInventory(ctx context.Context, productID string) (*InventoryResponse, error) {
	return c.GetInventory(ctx, InventoryRequest{
		ProductID: productID,
	})
}

// GetWarehouseInventory retrieves inventory for a specific warehouse.
func (c *Client) GetWarehouseInventory(ctx context.Context, warehouseID string) (*InventoryResponse, error) {
	return c.GetInventory(ctx, InventoryRequest{
		WarehouseID: warehouseID,
	})
}
