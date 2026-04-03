package fakturaxl

import (
	"errors"
	"fmt"
)

// ResponseCode is the numeric status code returned by the FakturaXL API in the <kod> XML element of each response.
type ResponseCode int

// Known API response codes.
// The list covers all documented codes.
// Additional undocumented codes are surfaced through *APIError with the raw numeric value.
const (
	CodeDocumentAdded          ResponseCode = 1
	CodeRateLimitExceeded      ResponseCode = 2
	CodeInvalidAPIToken        ResponseCode = 3
	CodeDocumentNotFound       ResponseCode = 4
	CodeDocumentRead           ResponseCode = 5
	CodeMissingRequiredField   ResponseCode = 6
	CodeInvalidDocumentType    ResponseCode = 7
	CodeInvalidDateFormat      ResponseCode = 8
	CodeBuyerNotFound          ResponseCode = 9
	CodeInvalidNIP             ResponseCode = 10
	CodeInvalidVATRate         ResponseCode = 11
	CodeInvalidQuantity        ResponseCode = 12
	CodeInvalidPrice           ResponseCode = 13
	CodeInvalidCurrency        ResponseCode = 14
	CodeInvalidPaymentMethod   ResponseCode = 15
	CodeInvalidPaymentStatus   ResponseCode = 16
	CodeInvalidLanguage        ResponseCode = 17
	CodeInvalidTemplate        ResponseCode = 18
	CodeInvalidDepartment      ResponseCode = 19
	CodeDocumentDeleted        ResponseCode = 20
	CodeInvalidWarehouse       ResponseCode = 21
	CodeInvalidProduct         ResponseCode = 22
	CodeEmailSent              ResponseCode = 23
	CodeInvalidEmailAddress    ResponseCode = 24
	CodeEmailNotSent           ResponseCode = 25
	CodeInvalidEmailAttachment ResponseCode = 26
	CodeInvalidCorrectionRef   ResponseCode = 27
	CodeCorrectionItemsMissing ResponseCode = 28
	CodeInvalidItemCount       ResponseCode = 29
	CodeInvalidOSSFields       ResponseCode = 30
	CodeInvalidKSeFRole        ResponseCode = 31
	CodeInvalidMarginType      ResponseCode = 32
	CodeStatusChanged          ResponseCode = 33
	CodeInvalidStatusChange    ResponseCode = 34
	CodePaymentAlreadyDone     ResponseCode = 35
	CodeInvalidPaymentDate     ResponseCode = 36
	CodeInvalidPaymentAmount   ResponseCode = 37
	CodeInvalidPaymentRef      ResponseCode = 38
	CodeInvalidTagFormat       ResponseCode = 39
	CodeTagNotFound            ResponseCode = 40
	CodeTagAlreadyExists       ResponseCode = 41
	CodeMaxTagsExceeded        ResponseCode = 42
	CodeDocumentLocked         ResponseCode = 43
	CodeDocumentAlreadySent    ResponseCode = 44
	CodeDocumentCancelled      ResponseCode = 45
	CodeInvalidDocumentState   ResponseCode = 46
	CodeInvalidRelDocument     ResponseCode = 47
	CodeRelDocumentNotFound    ResponseCode = 48
	CodeSentToKSeF             ResponseCode = 49
	CodeKSeFNotEnabled         ResponseCode = 50
	CodeKSeFConnectionError    ResponseCode = 51
	CodeKSeFAuthError          ResponseCode = 52
	CodeKSeFValidationError    ResponseCode = 53
	CodeKSeFDocumentRejected   ResponseCode = 54
	CodeKSeFSessionExpired     ResponseCode = 55
	CodeKSeFInvalidDocType     ResponseCode = 56
	CodeKSeFAlreadySent        ResponseCode = 57
	CodeKSeFPending            ResponseCode = 58
	CodeKSeFError              ResponseCode = 59
	CodeInvalidWarehouseDoc    ResponseCode = 60
	CodeTagsAdded              ResponseCode = 61
	CodeTagsRemoved            ResponseCode = 62
	CodeInvalidTagOperation    ResponseCode = 63
	CodeProductNotFound        ResponseCode = 64
	CodeInvalidProductData     ResponseCode = 65
	CodeWarehouseNotFound      ResponseCode = 66
	CodeClientNotFound         ResponseCode = 67
	CodeInvalidClientData      ResponseCode = 68
	CodeDepartmentNotFound     ResponseCode = 69
	CodeInvalidDepartmentData  ResponseCode = 70
	CodeInvalidPagination      ResponseCode = 71
	CodeInvalidDateRange       ResponseCode = 72
	CodeInvalidFilter          ResponseCode = 73
	CodeNoResults              ResponseCode = 74
	CodePermissionDenied       ResponseCode = 75
	CodePDFGenerated           ResponseCode = 210
	CodePDFNotAvailable        ResponseCode = 211
	CodeSystemError            ResponseCode = 900
)

// defaultMessages maps known response codes to human-readable English descriptions.
//
//nolint:gosec // No credentials here; gosec mis-identifies "API token" in string values.
var defaultMessages = map[ResponseCode]string{
	CodeDocumentAdded:          "document added successfully",
	CodeRateLimitExceeded:      "rate limit exceeded",
	CodeInvalidAPIToken:        "invalid API token",
	CodeDocumentNotFound:       "document not found",
	CodeDocumentRead:           "document read successfully",
	CodeMissingRequiredField:   "missing required field",
	CodeInvalidDocumentType:    "invalid document type",
	CodeInvalidDateFormat:      "invalid date format",
	CodeBuyerNotFound:          "buyer not found",
	CodeInvalidNIP:             "invalid NIP (tax ID)",
	CodeInvalidVATRate:         "invalid VAT rate",
	CodeInvalidQuantity:        "invalid quantity",
	CodeInvalidPrice:           "invalid price",
	CodeInvalidCurrency:        "invalid currency",
	CodeInvalidPaymentMethod:   "invalid payment method",
	CodeInvalidPaymentStatus:   "invalid payment status",
	CodeInvalidLanguage:        "invalid language",
	CodeInvalidTemplate:        "invalid template",
	CodeInvalidDepartment:      "invalid department",
	CodeDocumentDeleted:        "document deleted successfully",
	CodeInvalidWarehouse:       "invalid warehouse",
	CodeInvalidProduct:         "invalid product",
	CodeEmailSent:              "email sent successfully",
	CodeInvalidEmailAddress:    "invalid email address",
	CodeEmailNotSent:           "email not sent",
	CodeInvalidEmailAttachment: "invalid email attachment",
	CodeInvalidCorrectionRef:   "invalid corrective invoice reference",
	CodeCorrectionItemsMissing: "correction items missing",
	CodeInvalidItemCount:       "invalid item count",
	CodeInvalidOSSFields:       "invalid OSS fields",
	CodeInvalidKSeFRole:        "invalid KSeF role",
	CodeInvalidMarginType:      "invalid margin type",
	CodeStatusChanged:          "document status changed successfully",
	CodeInvalidStatusChange:    "invalid status change",
	CodePaymentAlreadyDone:     "payment already recorded",
	CodeInvalidPaymentDate:     "invalid payment date",
	CodeInvalidPaymentAmount:   "invalid payment amount",
	CodeInvalidPaymentRef:      "invalid payment reference",
	CodeInvalidTagFormat:       "invalid tag format",
	CodeTagNotFound:            "tag not found",
	CodeTagAlreadyExists:       "tag already exists",
	CodeMaxTagsExceeded:        "maximum number of tags exceeded",
	CodeDocumentLocked:         "document is locked",
	CodeDocumentAlreadySent:    "document already sent",
	CodeDocumentCancelled:      "document is canceled",
	CodeInvalidDocumentState:   "invalid document state",
	CodeInvalidRelDocument:     "invalid related document",
	CodeRelDocumentNotFound:    "related document not found",
	CodeSentToKSeF:             "document sent to KSeF successfully",
	CodeKSeFNotEnabled:         "KSeF is not enabled",
	CodeKSeFConnectionError:    "KSeF connection error",
	CodeKSeFAuthError:          "KSeF authentication error",
	CodeKSeFValidationError:    "KSeF validation error",
	CodeKSeFDocumentRejected:   "document rejected by KSeF",
	CodeKSeFSessionExpired:     "KSeF session expired",
	CodeKSeFInvalidDocType:     "invalid document type for KSeF",
	CodeKSeFAlreadySent:        "document already sent to KSeF",
	CodeKSeFPending:            "KSeF processing pending",
	CodeKSeFError:              "KSeF error",
	CodeInvalidWarehouseDoc:    "invalid warehouse document",
	CodeTagsAdded:              "tags added successfully",
	CodeTagsRemoved:            "tags removed successfully",
	CodeInvalidTagOperation:    "invalid tag operation",
	CodeProductNotFound:        "product not found",
	CodeInvalidProductData:     "invalid product data",
	CodeWarehouseNotFound:      "warehouse not found",
	CodeClientNotFound:         "client not found",
	CodeInvalidClientData:      "invalid client data",
	CodeDepartmentNotFound:     "department not found",
	CodeInvalidDepartmentData:  "invalid department data",
	CodeInvalidPagination:      "invalid pagination parameters",
	CodeInvalidDateRange:       "invalid date range",
	CodeInvalidFilter:          "invalid filter parameters",
	CodeNoResults:              "no results found",
	CodePermissionDenied:       "permission denied",
	CodePDFGenerated:           "PDF generated successfully",
	CodePDFNotAvailable:        "PDF not available",
	CodeSystemError:            "system error",
}

// ErrRateLimitExceeded is returned when the API reports code 2 (rate limit exceeded).
// It can also be returned by the context-aware Wait calls on the built-in rate limiters.
var ErrRateLimitExceeded = errors.New("fakturaxl: rate limit exceeded")

// APIError is returned when the FakturaXL API responds with an error code.
type APIError struct {
	// Code is the numeric response code from the API.
	Code ResponseCode
	// Message is the human-readable description.
	// Sourced from the <komunikat> element in the response, or from the built-in defaultMessages table.
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("fakturaxl: API error %d: %s", e.Code, e.Message)
}

// Is reports whether target matches this error by response code.
// This enables errors.Is(err, &APIError{Code: CodeDocumentNotFound}) to work correctly.
// Matching works even when the error has been wrapped with fmt.Errorf("%w", ...).
func (e *APIError) Is(target error) bool {
	var t *APIError
	if !errors.As(target, &t) {
		return false
	}
	return t.Code == e.Code
}

// codeMessage returns the best available message for a response code.
// Falls back to the built-in table when the API response did not include one.
func codeMessage(code ResponseCode, fromAPI string) string {
	if fromAPI != "" {
		return fromAPI
	}
	if msg, ok := defaultMessages[code]; ok {
		return msg
	}
	return fmt.Sprintf("unknown response code %d", int(code))
}

// checkCode evaluates a parsed response code against the expected success code.
// It returns an appropriate error when the response indicates failure.
//
// successCode == 0 is used for list endpoints that do not emit a success code.
// In that case, any non-zero response code is treated as an error.
// successCode != 0 requires an exact match.
func checkCode(code ResponseCode, message string, successCode ResponseCode) error {
	if code == 0 {
		// Element absent in response – normal for list endpoints.
		return nil
	}
	if code == CodeRateLimitExceeded {
		return ErrRateLimitExceeded
	}
	if successCode != 0 && code == successCode {
		return nil
	}
	return &APIError{Code: code, Message: codeMessage(code, message)}
}
