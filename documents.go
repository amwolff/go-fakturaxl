package fakturaxl

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
)

// GetDocument retrieves a single document by its ID.
//
// Endpoint: dokument_odczytaj.php (1 request/second).
func (c *Client) GetDocument(ctx context.Context, req *GetDocumentRequest) (*Document, error) {
	r := *req
	r.APIToken = c.apiToken
	var resp Document
	if err := c.do(ctx, limiterGetDocument, endpointGetDocument, &r, &resp, CodeDocumentRead); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateDocument issues a new document.
//
// Endpoint: dokument_dodaj.php (1 request/2 seconds).
func (c *Client) CreateDocument(ctx context.Context, req *CreateDocumentRequest) (*CreateDocumentResponse, error) {
	r := *req
	r.APIToken = c.apiToken
	var resp CreateDocumentResponse
	if err := c.do(ctx, limiterCreateDocument, endpointCreateDocument, &r, &resp, CodeDocumentAdded); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetPDF fetches the PDF for a document using the GET variant of the PDF endpoint (pdf.php).
// The returned bytes are the raw PDF file.
//
// Note: the API token is passed as a URL query parameter and may appear in server access logs.
// Use GetPDFByID (POST variant) when token confidentiality in logs is required.
//
// Endpoint: pdf.php (1 request/second).
func (c *Client) GetPDF(ctx context.Context, documentID int64) (*PDFResponse, error) {
	params := url.Values{
		"api_token":   {c.apiToken},
		"dokument_id": {strconv.FormatInt(documentID, 10)},
	}
	data, err := c.doGet(ctx, limiterGetPDF, endpointGetPDFGet, params)
	if err != nil {
		return nil, err
	}
	return &PDFResponse{PDF: data}, nil
}

// GetPDFByID fetches the PDF for a document using the POST variant of the PDF endpoint (pdf_p.php).
// The PDF is base64-encoded in the XML response and decoded before being returned.
//
// Endpoint: pdf_p.php (1 request/second).
func (c *Client) GetPDFByID(ctx context.Context, req *GetPDFByIDRequest) (*PDFResponse, error) {
	r := *req
	r.APIToken = c.apiToken
	var resp pdfPostResponse
	// pdf_p.php returns CodePDFGenerated (210) on success.
	// Absent <kod> (zero) is also treated as success by checkCode.
	if err := c.do(ctx, limiterGetPDF, endpointGetPDFPost, &r, &resp, CodePDFGenerated); err != nil {
		return nil, err
	}
	if resp.PDF == "" {
		return nil, fmt.Errorf("fakturaxl: pdf_p.php returned empty PDF data")
	}
	pdfBytes, err := base64.StdEncoding.DecodeString(resp.PDF)
	if err != nil {
		return nil, fmt.Errorf("fakturaxl: decode PDF: %w", err)
	}
	return &PDFResponse{PDF: pdfBytes}, nil
}

// SendEmail sends the document to the buyer's email address.
//
// Endpoint: wyslanie_faktury_do_klienta_emailem.php (1 request/second).
func (c *Client) SendEmail(ctx context.Context, req *SendEmailRequest) error {
	r := *req
	r.APIToken = c.apiToken
	return c.do(ctx, limiterSendEmail, endpointSendEmail, &r, nil, CodeEmailSent)
}

// DeleteDocument permanently removes a document.
//
// Endpoint: dokument_del.php (1 request/second).
func (c *Client) DeleteDocument(ctx context.Context, req *DeleteDocumentRequest) error {
	r := *req
	r.APIToken = c.apiToken
	return c.do(ctx, limiterDeleteDocument, endpointDeleteDocument, &r, nil, CodeDocumentDeleted)
}

// SendToKSeF submits a document to the National e-Invoice System (KSeF).
//
// Endpoint: dokument_ksef_wyslanie.php (1 request/second).
func (c *Client) SendToKSeF(ctx context.Context, req *SendToKSeFRequest) error {
	r := *req
	r.APIToken = c.apiToken
	return c.do(ctx, limiterSendToKSeF, endpointSendToKSeF, &r, nil, CodeSentToKSeF)
}

// ChangeDocumentStatus updates the payment status of a document.
// It can optionally record individual payment installments.
//
// Endpoint: dokument_edycja.php (1 request/second).
func (c *Client) ChangeDocumentStatus(ctx context.Context, req *ChangeStatusRequest) (*ChangeStatusResponse, error) {
	r := *req
	r.APIToken = c.apiToken
	var resp ChangeStatusResponse
	if err := c.do(ctx, limiterChangeStatus, endpointChangeStatus, &r, &resp, CodeStatusChanged); err != nil {
		return nil, err
	}
	return &resp, nil
}
