package fakturaxl

import (
	"context"
	"fmt"
)

// SendInvoiceByEmail sends an invoice to the specified email address.
func (c *Client) SendInvoiceByEmail(ctx context.Context, req SendEmailRequest) error {
	internalReq := &sendEmailRequest{
		APIToken:         c.apiToken,
		SendEmailRequest: req,
	}

	var resp SendEmailResponse
	if err := c.do(ctx, endpointSendEmail, internalReq, &resp); err != nil {
		return fmt.Errorf("send invoice by email: %w", err)
	}

	return checkResponse(resp.Code, resp.Message)
}
