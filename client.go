// Package fakturaxl provides a Go client for the Faktura XL Polish accounting software API.
package fakturaxl

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

const (
	// DefaultBaseURL is the default API base URL.
	DefaultBaseURL = "https://program.fakturaxl.pl/api"
	// DefaultTimeout is the default HTTP client timeout.
	DefaultTimeout = 30 * time.Second
	// Version is the client library version.
	Version = "devel"
	// userAgent is the User-Agent header sent with all requests.
	userAgent = "go-fakturaxl/" + Version
)

// API endpoint constants.
const (
	endpointCreateDocument  = "dokument_dodaj.php"
	endpointGetDocument     = "dokument_odczytaj.php"
	endpointUpdateDocument  = "dokument_edycja.php"
	endpointDeleteDocument  = "dokument_del.php"
	endpointGetPDF          = "pdf_p.php"
	endpointSendEmail       = "wyslanie_faktury_do_klienta_emailem.php"
	endpointKSeFSubmit      = "dokument_ksef_wyslanie.php"
	endpointKSeFGetNumber   = "dokument_ksef_pobranie_nadanego_numeru.php"
	endpointListDocuments   = "lista_dokumentow.php"
	endpointListClients     = "lista_klientow.php"
	endpointListProducts    = "lista_produktow.php"
	endpointListDepartments = "lista_dzialow.php"
	endpointListWarehouses  = "lista_magazynow.php"
	endpointAddTags         = "tagi_dodawanie.php"
	endpointRemoveTags      = "tagi_kasowanie.php"
	endpointGetInventory    = "ilosc_produktow_w_magazynie.php"
)

// Rate limits per endpoint as specified by Faktura XL API documentation.
// See: https://www.fakturaxl.pl/api
var endpointRateLimits = map[string]rate.Limit{
	endpointCreateDocument: rate.Limit(0.5), // 1 request per 2 seconds
	endpointListDocuments:  rate.Limit(0.2), // 1 request per 5 seconds
	endpointListProducts:   rate.Limit(0.1), // 1 request per 10 seconds
	endpointGetInventory:   rate.Limit(0.1), // 1 request per 10 seconds
	endpointListClients:    rate.Limit(0.1), // 1 request per 10 seconds
	// All other endpoints: 1 request per 1 second (defaultEndpointRate)
}

const (
	defaultEndpointRate = rate.Limit(1)
	defaultBurst        = 1
)

// Client is a Faktura XL API client.
type Client struct {
	baseURL      string
	apiToken     string
	httpClient   *http.Client
	rateLimiters map[string]*rate.Limiter
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets a custom base URL for the API.
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		c.httpClient = client
	}
}

// Internal request types with APIToken for XML marshaling.
// These wrap user-provided types and add the required APIToken field.

type documentRequest struct {
	XMLName  xml.Name `xml:"dokument"`
	APIToken string   `xml:"api_token"`
	Document
}

type updateDocumentRequest struct {
	XMLName  xml.Name `xml:"dokument"`
	APIToken string   `xml:"api_token"`
	UpdateDocumentRequest
}

type sendEmailRequest struct {
	XMLName  xml.Name `xml:"dokument"`
	APIToken string   `xml:"api_token"`
	SendEmailRequest
}

type listDocumentsRequest struct {
	XMLName  xml.Name `xml:"dokument"`
	APIToken string   `xml:"api_token"`
	ListDocumentsRequest
}

type listClientsRequest struct {
	XMLName  xml.Name `xml:"dokument"`
	APIToken string   `xml:"api_token"`
	ListClientsRequest
}

type listProductsRequest struct {
	XMLName  xml.Name `xml:"dokument"`
	APIToken string   `xml:"api_token"`
	ListProductsRequest
}

type inventoryRequest struct {
	XMLName  xml.Name `xml:"dokument"`
	APIToken string   `xml:"api_token"`
	InventoryRequest
}

// Simple internal request types for operations with only documentID parameter.
type documentIDRequest struct {
	XMLName    xml.Name   `xml:"dokument"`
	APIToken   string     `xml:"api_token"`
	DocumentID DocumentID `xml:"dokument_id"`
}

// Internal request type for tag operations.
type tagRequest struct {
	XMLName    xml.Name   `xml:"dokument"`
	APIToken   string     `xml:"api_token"`
	DocumentID DocumentID `xml:"dokument_id"`
	Tags       string     `xml:"tagi"`
}

// Internal request type for list operations with no parameters.
type apiTokenRequest struct {
	XMLName  xml.Name `xml:"dokument"`
	APIToken string   `xml:"api_token"`
}

// allEndpoints lists all API endpoints for pre-initializing rate limiters.
var allEndpoints = []string{
	endpointCreateDocument,
	endpointGetDocument,
	endpointUpdateDocument,
	endpointDeleteDocument,
	endpointGetPDF,
	endpointSendEmail,
	endpointKSeFSubmit,
	endpointKSeFGetNumber,
	endpointListDocuments,
	endpointListClients,
	endpointListProducts,
	endpointListDepartments,
	endpointListWarehouses,
	endpointAddTags,
	endpointRemoveTags,
	endpointGetInventory,
}

// New creates a new Faktura XL API client.
func New(apiToken string, opts ...Option) *Client {
	c := &Client{
		baseURL:      DefaultBaseURL,
		apiToken:     apiToken,
		httpClient:   &http.Client{Timeout: DefaultTimeout},
		rateLimiters: make(map[string]*rate.Limiter, len(allEndpoints)),
	}

	for _, opt := range opts {
		opt(c)
	}

	// Pre-initialize rate limiters for all endpoints
	for _, endpoint := range allEndpoints {
		r := defaultEndpointRate
		if endpointRate, ok := endpointRateLimits[endpoint]; ok {
			r = endpointRate
		}
		c.rateLimiters[endpoint] = rate.NewLimiter(r, defaultBurst)
	}

	return c
}

// getLimiter returns the rate limiter for the given endpoint.
func (c *Client) getLimiter(endpoint string) *rate.Limiter {
	return c.rateLimiters[endpoint]
}

// errorResponse is used to parse error responses from the API.
// Error responses always use <dokument> root element with status code and message.
type errorResponse struct {
	XMLName xml.Name `xml:"dokument"`
	Code    int      `xml:"kod"`
	Message string   `xml:"komunikat,omitempty"`
}

// do performs an HTTP request with rate limiting and error handling.
func (c *Client) do(ctx context.Context, endpoint string, request any, response any) error {
	// Get or create the rate limiter for this endpoint
	limiter := c.getLimiter(endpoint)

	// Wait for rate limiter
	if err := limiter.Wait(ctx); err != nil {
		return fmt.Errorf("rate limiter: %w", err)
	}

	// Marshal request to XML
	xmlData, err := xml.Marshal(request)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	// Add XML declaration
	xmlData = append([]byte(xml.Header), xmlData...)

	// Create HTTP request
	url := c.baseURL + "/" + endpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(xmlData))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/xml; charset=utf-8")
	req.Header.Set("User-Agent", userAgent)

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	// First, try to unmarshal into the expected response type
	if err := xml.Unmarshal(body, response); err != nil {
		// If unmarshal fails, it might be an error response with <dokument> root
		// Try to parse it as an error response
		var errResp errorResponse
		if xmlErr := xml.Unmarshal(body, &errResp); xmlErr == nil {
			// Successfully parsed as error response, check if it's actually an error
			if apiErr := errorFromCode(errResp.Code, errResp.Message); apiErr != nil {
				return apiErr
			}
		}
		// If error response parsing also failed or it wasn't an error, return original error
		return fmt.Errorf("unmarshal response: %w", err)
	}

	return nil
}

// checkResponse checks the API response code and returns an error if not successful.
func checkResponse(code int, message string) error {
	return errorFromCode(code, message)
}
