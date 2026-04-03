package fakturaxl

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

const (
	defaultBaseURL     = "https://program.fakturaxl.pl/api/"
	defaultHTTPTimeout = 300 * time.Second
	userAgent          = "go-fakturaxl"

	// maxResponseBytes caps the size of any single HTTP response body.
	// It guards against unbounded memory growth from misbehaving servers.
	maxResponseBytes = 32 << 20 // 32 MiB
)

// Limiter indices – derived from iota so the count is always self-consistent.
const (
	limiterGetDocument = iota
	limiterCreateDocument
	limiterGetPDF
	limiterSendEmail
	limiterDeleteDocument
	limiterSendToKSeF
	limiterListDepartments
	limiterListDocuments
	limiterListWarehouses
	limiterListProducts
	limiterListProductQtys
	limiterListClients
	limiterChangeStatus
	limiterAddTags
	limiterRemoveTags

	limiterCount // must remain last
)

const (
	endpointGetDocument     = "dokument_odczytaj.php"
	endpointCreateDocument  = "dokument_dodaj.php"
	endpointGetPDFGet       = "pdf.php"
	endpointGetPDFPost      = "pdf_p.php"
	endpointSendEmail       = "wyslanie_faktury_do_klienta_emailem.php"
	endpointDeleteDocument  = "dokument_del.php"
	endpointSendToKSeF      = "dokument_ksef_wyslanie.php"
	endpointListDepartments = "dokument_lista_dzialow.php"
	endpointListDocuments   = "lista_dokumentow.php"
	endpointListWarehouses  = "lista_magazynow.php"
	endpointListProducts    = "lista_produktow.php"
	endpointListProductQtys = "ilosc_produktow_w_magazynie.php"
	endpointListClients     = "lista_klientow.php"
	endpointChangeStatus    = "dokument_edycja.php"
	endpointAddTags         = "tagi_dodawanie.php"
	endpointRemoveTags      = "tagi_kasowanie.php"
)

// Client is an authenticated FakturaXL API client.
// It is safe for concurrent use.
// Each endpoint has its own rate limiter that serializes requests transparently.
type Client struct {
	apiToken   string
	baseURL    string
	httpClient *http.Client
	limiters   [limiterCount]*rate.Limiter
}

// Option configures a Client.
// An Option may return an error to signal invalid configuration.
type Option func(*Client) error

// WithHTTPClient overrides the default HTTP client (which has a 300-second timeout).
// The caller is responsible for setting an appropriate timeout on the supplied client.
// The default timeout guarantee no longer applies.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) error {
		c.httpClient = hc
		return nil
	}
}

// WithBaseURL overrides the API base URL.
// Primarily useful for tests that point at a local mock server.
// The URL must end with a slash and use the http or https scheme.
func WithBaseURL(u string) Option {
	return func(c *Client) error {
		if !strings.HasSuffix(u, "/") {
			return fmt.Errorf("fakturaxl: WithBaseURL: URL must end with a slash")
		}
		parsed, err := url.ParseRequestURI(u)
		if err != nil {
			return fmt.Errorf("fakturaxl: WithBaseURL: invalid URL: %w", err)
		}
		if parsed.Scheme != "https" && parsed.Scheme != "http" {
			return fmt.Errorf("fakturaxl: WithBaseURL: URL must use https or http scheme, got %q", parsed.Scheme)
		}
		c.baseURL = u
		return nil
	}
}

// NewClient constructs a Client authenticated with apiToken.
// Options are applied in order.
func NewClient(apiToken string, opts ...Option) (*Client, error) {
	if apiToken == "" {
		return nil, fmt.Errorf("fakturaxl: apiToken must not be empty")
	}
	c := &Client{
		apiToken: apiToken,
		baseURL:  defaultBaseURL,
		httpClient: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
		limiters: newLimiters(),
	}
	for _, o := range opts {
		if err := o(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// newLimiters creates one rate.Limiter per endpoint with the documented limits.
func newLimiters() [limiterCount]*rate.Limiter {
	one := func(d time.Duration) *rate.Limiter {
		return rate.NewLimiter(rate.Every(d), 1)
	}
	return [limiterCount]*rate.Limiter{
		limiterGetDocument:     one(time.Second),      // 1/s
		limiterCreateDocument:  one(2 * time.Second),  // 1/2s
		limiterGetPDF:          one(time.Second),      // 1/s
		limiterSendEmail:       one(time.Second),      // 1/s
		limiterDeleteDocument:  one(time.Second),      // 1/s
		limiterSendToKSeF:      one(time.Second),      // 1/s
		limiterListDepartments: one(time.Second),      // 1/s
		limiterListDocuments:   one(5 * time.Second),  // 1/5s
		limiterListWarehouses:  one(time.Second),      // 1/s
		limiterListProducts:    one(10 * time.Second), // 1/10s
		limiterListProductQtys: one(10 * time.Second), // 1/10s
		limiterListClients:     one(10 * time.Second), // 1/10s
		limiterChangeStatus:    one(time.Second),      // 1/s
		limiterAddTags:         one(time.Second),      // 1/s
		limiterRemoveTags:      one(time.Second),      // 1/s
	}
}

// apiCredential carries the XML root element and API token for request marshaling.
// Client methods set APIToken automatically; callers should not modify it.
type apiCredential struct {
	XMLName  xml.Name `xml:"root"`
	APIToken string   `xml:"api_token"` //nolint:gosec
}

// do executes a single XML POST request against the named endpoint.
// It applies the appropriate rate limiter before sending.
//
// reqBody is marshaled to XML and sent as the request body.
// The response XML is unmarshaled into respDest.
// If successCode is non-zero the response code must match it exactly.
// Passing zero is appropriate for list endpoints that do not emit a success code.
func (c *Client) do(
	ctx context.Context,
	limiterIdx int,
	endpoint string,
	reqBody any,
	respDest any,
	successCode ResponseCode,
) error {
	if err := c.limiters[limiterIdx].Wait(ctx); err != nil {
		return fmt.Errorf("fakturaxl: rate limiter: %w", err)
	}

	data, err := xml.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("fakturaxl: marshal request: %w", err)
	}
	body := append([]byte(xml.Header), data...)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+endpoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("fakturaxl: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/xml; charset=utf-8")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req) //nolint:gosec // baseURL is caller-controlled by design (WithBaseURL option).
	if err != nil {
		return fmt.Errorf("fakturaxl: http: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	lr := io.LimitReader(resp.Body, maxResponseBytes+1)
	respData, err := io.ReadAll(lr)
	if err != nil {
		return fmt.Errorf("fakturaxl: read response: %w", err)
	}
	if len(respData) > maxResponseBytes {
		return fmt.Errorf("fakturaxl: response from %s exceeds %d bytes", endpoint, maxResponseBytes)
	}

	// First pass: extract the response code without caring about the root element name or the remaining fields.
	var codeCheck struct {
		Code    ResponseCode `xml:"kod"`
		Message string       `xml:"komunikat"`
	}
	// Best-effort; ignore unmarshal errors at this stage.
	_ = xml.Unmarshal(respData, &codeCheck)

	if err := checkCode(codeCheck.Code, codeCheck.Message, successCode); err != nil {
		return err
	}

	if respDest != nil {
		if err := xml.Unmarshal(respData, respDest); err != nil {
			return fmt.Errorf("fakturaxl: unmarshal response: %w", err)
		}
	}

	return nil
}

// doGet performs a GET request against endpoint with the supplied query parameters.
// It applies the appropriate rate limiter before sending.
// It returns the raw response body, which for pdf.php is the binary PDF data.
//
// Note: the api_token is passed as a URL query parameter for this endpoint, which may expose it in server logs.
// Prefer GetPDFByID (POST variant) when token confidentiality in logs is required.
func (c *Client) doGet(
	ctx context.Context,
	limiterIdx int,
	endpoint string,
	params url.Values,
) ([]byte, error) {
	if err := c.limiters[limiterIdx].Wait(ctx); err != nil {
		return nil, fmt.Errorf("fakturaxl: rate limiter: %w", err)
	}

	u := c.baseURL + endpoint
	if len(params) > 0 {
		u += "?" + params.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("fakturaxl: create request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req) //nolint:gosec // baseURL is caller-controlled by design (WithBaseURL option).
	if err != nil {
		return nil, fmt.Errorf("fakturaxl: http: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	lr := io.LimitReader(resp.Body, maxResponseBytes+1)
	data, err := io.ReadAll(lr)
	if err != nil {
		return nil, fmt.Errorf("fakturaxl: read response: %w", err)
	}
	if len(data) > maxResponseBytes {
		return nil, fmt.Errorf("fakturaxl: response from %s exceeds %d bytes", endpoint, maxResponseBytes)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("fakturaxl: %s: empty response body", endpoint)
	}

	// If the server returned XML (error response) rather than binary PDF, surface the error code.
	if data[0] == '<' {
		var codeCheck struct {
			Code    ResponseCode `xml:"kod"`
			Message string       `xml:"komunikat"`
		}
		if xmlErr := xml.Unmarshal(data, &codeCheck); xmlErr == nil && codeCheck.Code != 0 {
			if err := checkCode(codeCheck.Code, codeCheck.Message, 0); err != nil {
				return nil, err
			}
		}
	}

	return data, nil
}
