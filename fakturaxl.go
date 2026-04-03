// Package fakturaxl provides a Go client for the FakturaXL Polish accounting API (https://www.fakturaxl.pl/api).
// The API is XML-over-HTTPS with per-endpoint rate limits enforced transparently by the client.
//
// Usage:
//
//	client := fakturaxl.NewClient("your-api-token")
//	doc, err := client.GetDocument(ctx, &fakturaxl.GetDocumentRequest{
//	    DocumentID: 12345,
//	})
package fakturaxl
