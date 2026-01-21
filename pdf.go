package fakturaxl

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
)

// GetPDF retrieves a document as a PDF (base64 encoded).
func (c *Client) GetPDF(ctx context.Context, documentID DocumentID) ([]byte, error) {
	req := &documentIDRequest{
		APIToken:   c.apiToken,
		DocumentID: documentID,
	}

	var resp PDFResponse
	if err := c.do(ctx, endpointGetPDF, req, &resp); err != nil {
		return nil, fmt.Errorf("get PDF: %w", err)
	}

	if err := checkResponse(resp.Code, resp.Message); err != nil {
		return nil, err
	}

	// Decode base64 PDF
	pdfData, err := base64.StdEncoding.DecodeString(resp.PDF)
	if err != nil {
		return nil, fmt.Errorf("decode PDF: %w", err)
	}

	return pdfData, nil
}

// GetPDFURL returns a URL for viewing/downloading a PDF directly.
// The documentCode is the kod_dokumentu from the document response.
// Mode can be PDFModeView (view in browser) or PDFModeDownload (download as attachment).
func (c *Client) GetPDFURL(documentCode DocumentCode, mode PDFMode) string {
	params := url.Values{}
	params.Set("k", string(documentCode))
	params.Set("pdf", string(mode))

	return c.baseURL + "/pdf.php?" + params.Encode()
}
