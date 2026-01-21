package fakturaxl

import "encoding/xml"

// DocumentID is a unique identifier for a document in the Faktura XL system.
// Use this for most API operations (get, update, delete, etc.).
type DocumentID string

// DocumentCode is a unique code for a document, used primarily for PDF URLs.
// This is different from DocumentID and should not be confused with it.
type DocumentCode string

// DocumentType represents the type of document (typ_faktury).
type DocumentType int

// Document type constants.
const (
	DocumentTypeVATInvoice        DocumentType = 0  // Faktura VAT
	DocumentTypeProforma          DocumentType = 1  // Faktura Proforma
	DocumentTypeCorrectionInvoice DocumentType = 4  // Faktura Korygująca
	DocumentTypeReceipt           DocumentType = 6  // Paragon
	DocumentTypeFinalInvoice      DocumentType = 3  // Faktura Końcowa
	DocumentTypeAdvanceInvoice    DocumentType = 11 // Faktura Zaliczkowa
	DocumentTypeMarginInvoice     DocumentType = 7  // Faktura Marża
	DocumentTypeExportInvoice     DocumentType = 12 // Faktura Eksportowa
	DocumentTypeInternalInvoice   DocumentType = 16 // Faktura Wewnętrzna
	DocumentTypeReceiptInvoice    DocumentType = 14 // Faktura do paragonu
)

// PaymentStatus represents the payment status of a document.
type PaymentStatus int

// Payment status constants.
const (
	PaymentStatusUnpaid  PaymentStatus = 0
	PaymentStatusPartial PaymentStatus = 1
	PaymentStatusPaid    PaymentStatus = 2
)

// PaymentMethod represents the payment method (rodzaj_platnosci).
type PaymentMethod string

// Payment method constants.
const (
	PaymentMethodTransfer     PaymentMethod = "Przelew"
	PaymentMethodCash         PaymentMethod = "Gotówka"
	PaymentMethodCard         PaymentMethod = "Karta płatnicza"
	PaymentMethodBLIK         PaymentMethod = "BLIK"
	PaymentMethodPrzelewy24   PaymentMethod = "Przelewy24"
	PaymentMethodPayU         PaymentMethod = "PayU"
	PaymentMethodPayPal       PaymentMethod = "PayPal"
	PaymentMethodCompensation PaymentMethod = "Kompensata"
)

// ClientType represents whether the client is a company or individual.
type ClientType int

// Client type constants.
const (
	ClientTypeCompany    ClientType = 0
	ClientTypeIndividual ClientType = 1
)

// Language represents the document language.
type Language int

// Language constants.
const (
	LanguagePolish  Language = 0
	LanguageEnglish Language = 1
	LanguageGerman  Language = 2
	LanguageFrench  Language = 3
)

// VATRate represents common VAT rates.
type VATRate string

// VAT rate constants.
const (
	VATRate23 VATRate = "23"
	VATRate8  VATRate = "8"
	VATRate5  VATRate = "5"
	VATRate0  VATRate = "0"
	VATRateZW VATRate = "zw" // Exempt
	VATRateNP VATRate = "np" // Not applicable
	VATRateOO VATRate = "oo" // Reverse charge
)

// PDFMode represents the PDF download mode.
type PDFMode string

// PDF mode constants.
const (
	PDFModeView     PDFMode = "1" // View in browser
	PDFModeDownload PDFMode = "2" // Download attachment
)

// GTUSymbol represents GTU (tax group) symbols for items.
type GTUSymbol string

// GTU symbol constants.
const (
	GTUNone GTUSymbol = ""
	GTU01   GTUSymbol = "GTU_01" // Alcoholic beverages
	GTU02   GTUSymbol = "GTU_02" // Fuels
	GTU03   GTUSymbol = "GTU_03" // Heating oils
	GTU04   GTUSymbol = "GTU_04" // Tobacco products
	GTU05   GTUSymbol = "GTU_05" // Waste
	GTU06   GTUSymbol = "GTU_06" // Electronic devices
	GTU07   GTUSymbol = "GTU_07" // Vehicles and parts
	GTU08   GTUSymbol = "GTU_08" // Precious metals
	GTU09   GTUSymbol = "GTU_09" // Medicines
	GTU10   GTUSymbol = "GTU_10" // Buildings
	GTU11   GTUSymbol = "GTU_11" // Greenhouse gas emissions
	GTU12   GTUSymbol = "GTU_12" // Intangible services
	GTU13   GTUSymbol = "GTU_13" // Transport services
)

// Seller represents seller information in a document.
type Seller struct {
	Name        string `xml:"nazwa,omitempty"`
	NIP         string `xml:"nip,omitempty"`
	Street      string `xml:"ulica_i_numer,omitempty"`
	PostalCode  string `xml:"kod_pocztowy,omitempty"`
	City        string `xml:"miejscowosc,omitempty"`
	Country     string `xml:"kraj,omitempty"`
	Email       string `xml:"email,omitempty"`
	Phone       string `xml:"telefon,omitempty"`
	Fax         string `xml:"fax,omitempty"`
	Website     string `xml:"www,omitempty"`
	BankAccount string `xml:"nr_konta_bankowego,omitempty"`
}

// Buyer represents buyer/client information in a document.
type Buyer struct {
	Type        ClientType `xml:"firma_lub_osoba_prywatna,omitempty"`
	Name        string     `xml:"nazwa,omitempty"`
	FirstName   string     `xml:"imie,omitempty"`
	LastName    string     `xml:"nazwisko,omitempty"`
	NIP         string     `xml:"nip,omitempty"`
	Street      string     `xml:"ulica_i_numer,omitempty"`
	PostalCode  string     `xml:"kod_pocztowy,omitempty"`
	City        string     `xml:"miejscowosc,omitempty"`
	Country     string     `xml:"kraj,omitempty"`
	Email       string     `xml:"email,omitempty"`
	Phone       string     `xml:"telefon,omitempty"`
	BankAccount string     `xml:"nr_konta_bankowego,omitempty"`
}

// LineItem represents a single item/line in a document.
type LineItem struct {
	Name        string    `xml:"nazwa"`
	Quantity    Quantity  `xml:"ilosc"`
	Unit        string    `xml:"jm,omitempty"`
	VAT         VATRate   `xml:"vat"`
	GrossValue  Amount    `xml:"wartosc_brutto,omitempty"`
	NetValue    Amount    `xml:"wartosc_netto,omitempty"`
	ProductCode string    `xml:"kod_produktu,omitempty"`
	ProductID   string    `xml:"produkt_id,omitempty"`
	GTUSymbol   GTUSymbol `xml:"symbol_gtu,omitempty"`
	PKWiU       string    `xml:"pkwiu,omitempty"`
	Description string    `xml:"opis,omitempty"`
	Discount    Amount    `xml:"rabat,omitempty"`
}

// Document represents a full document structure for creation.
type Document struct {
	DocumentType     DocumentType  `xml:"typ_faktury"`
	InvoiceNumber    string        `xml:"numer_faktury,omitempty"`
	IssueDate        string        `xml:"data_wystawienia"`
	SaleDate         string        `xml:"data_sprzedazy,omitempty"`
	PaymentDeadline  string        `xml:"termin_platnosci_data,omitempty"`
	Currency         string        `xml:"waluta,omitempty"`
	PaymentMethod    PaymentMethod `xml:"rodzaj_platnosci,omitempty"`
	Language         Language      `xml:"jezyk,omitempty"`
	Seller           *Seller       `xml:"sprzedawca,omitempty"`
	Buyer            *Buyer        `xml:"nabywca,omitempty"`
	LineItems        []LineItem    `xml:"faktura_pozycje,omitempty"`
	Notes            string        `xml:"uwagi,omitempty"`
	InternalNotes    string        `xml:"notatki,omitempty"`
	PaidAmount       Amount        `xml:"zaplacono,omitempty"`
	PaymentStatus    PaymentStatus `xml:"status_platnosci,omitempty"`
	DepartmentID     string        `xml:"dzial_id,omitempty"`
	WarehouseID      string        `xml:"magazyn_id,omitempty"`
	ExchangeRate     Amount        `xml:"kurs_waluty,omitempty"`
	ExchangeRateDate string        `xml:"data_kursu,omitempty"`
	SplitPayment     string        `xml:"split_payment,omitempty"`
	ReverseCharge    string        `xml:"odwrotne_obciazenie,omitempty"`
	CorrectedInvoice string        `xml:"korygowana_faktura,omitempty"`
	CorrectionReason string        `xml:"powod_korekty,omitempty"`
}

// DocumentResponse represents the API response after creating/reading a document.
type DocumentResponse struct {
	XMLName         xml.Name     `xml:"dokument"`
	Code            int          `xml:"kod"`
	Message         string       `xml:"komunikat,omitempty"`
	DocumentID      DocumentID   `xml:"dokument_id,omitempty"`
	DocumentNumber  string       `xml:"dokument_nr,omitempty"`
	DocumentCode    DocumentCode `xml:"unikatowy_kod,omitempty"`
	GrossTotal      Amount       `xml:"brutto,omitempty"`
	NetTotal        Amount       `xml:"netto,omitempty"`
	VATTotal        Amount       `xml:"vat,omitempty"`
	Currency        string       `xml:"waluta,omitempty"`
	IssueDate       string       `xml:"data_wystawienia,omitempty"`
	SaleDate        string       `xml:"data_sprzedazy,omitempty"`
	PaymentDeadline string       `xml:"termin_platnosci,omitempty"`
	PaymentMethod   string       `xml:"forma_platnosci,omitempty"`
	PaymentStatus   string       `xml:"status_platnosci,omitempty"`
	Seller          *Seller      `xml:"sprzedawca,omitempty"`
	Buyer           *Buyer       `xml:"nabywca,omitempty"`
}

// UpdateDocumentRequest represents a document update request.
type UpdateDocumentRequest struct {
	DocumentID    DocumentID    `xml:"dokument_id"`
	PaymentStatus PaymentStatus `xml:"status_platnosci,omitempty"`
	PaidAmount    Amount        `xml:"zaplacono,omitempty"`
	Notes         string        `xml:"uwagi,omitempty"`
}

// PDFResponse represents the API response for PDF download.
type PDFResponse struct {
	XMLName xml.Name `xml:"dokument"`
	Code    int      `xml:"kod"`
	Message string   `xml:"komunikat,omitempty"`
	PDF     string   `xml:"pdf,omitempty"` // Base64 encoded PDF
}

// SendEmailRequest represents a request to send invoice via email.
type SendEmailRequest struct {
	DocumentID DocumentID `xml:"dokument_id"`
	Email      string     `xml:"email"`
	Subject    string     `xml:"temat,omitempty"`
	Message    string     `xml:"tresc,omitempty"`
	SendCopy   string     `xml:"kopia,omitempty"` // "1" to send copy to sender
}

// SendEmailResponse represents the API response for email sending.
type SendEmailResponse struct {
	XMLName xml.Name `xml:"dokument"`
	Code    int      `xml:"kod"`
	Message string   `xml:"komunikat,omitempty"`
}

// KSeFResponse represents the API response for KSeF operations.
type KSeFResponse struct {
	XMLName    xml.Name `xml:"dokument"`
	Code       int      `xml:"kod"`
	Message    string   `xml:"komunikat,omitempty"`
	KSeFNumber string   `xml:"numer_ksef,omitempty"`
	KSeFStatus string   `xml:"status_ksef,omitempty"`
}

// ListDocumentsRequest represents a request to list documents.
type ListDocumentsRequest struct {
	DateFrom     string `xml:"data_od,omitempty"`
	DateTo       string `xml:"data_do,omitempty"`
	UpdatedFrom  string `xml:"aktualizacja_od,omitempty"`
	UpdatedTo    string `xml:"aktualizacja_do,omitempty"`
	Page         int    `xml:"strona,omitempty"`
	Limit        int    `xml:"limit,omitempty"`
	DocumentType string `xml:"typ,omitempty"`
}

// DocumentSummary represents a document in a list response.
type DocumentSummary struct {
	ID            string `xml:"id"`
	Number        string `xml:"numer"`
	DocumentCode  string `xml:"kod_dokumentu"`
	Type          string `xml:"typ"`
	IssueDate     string `xml:"data_wystawienia"`
	SaleDate      string `xml:"data_sprzedazy"`
	GrossTotal    Amount `xml:"brutto"`
	NetTotal      Amount `xml:"netto"`
	Currency      string `xml:"waluta"`
	PaymentStatus string `xml:"status_platnosci"`
	BuyerName     string `xml:"nabywca_nazwa"`
	BuyerNIP      string `xml:"nabywca_nip"`
}

// ListDocumentsResponse represents the API response for document listing.
type ListDocumentsResponse struct {
	XMLName   xml.Name          `xml:"dokumenty"`
	Code      int               `xml:"kod"`
	Message   string            `xml:"komunikat,omitempty"`
	Documents []DocumentSummary `xml:"dokument"`
	Total     int               `xml:"razem,omitempty"`
	Page      int               `xml:"strona,omitempty"`
	Pages     int               `xml:"stron,omitempty"`
}

// ListClientsRequest represents a request to list clients.
type ListClientsRequest struct {
	Page   int    `xml:"strona,omitempty"`
	Limit  int    `xml:"limit,omitempty"`
	Search string `xml:"szukaj,omitempty"`
}

// ClientSummary represents a client in a list response.
type ClientSummary struct {
	ID         string `xml:"id"`
	Name       string `xml:"nazwa"`
	NIP        string `xml:"nip"`
	Street     string `xml:"ulica"`
	PostalCode string `xml:"kod_pocztowy"`
	City       string `xml:"miejscowosc"`
	Country    string `xml:"kraj"`
	Email      string `xml:"email"`
	Phone      string `xml:"telefon"`
}

// ListClientsResponse represents the API response for client listing.
type ListClientsResponse struct {
	XMLName xml.Name        `xml:"dokumenty"`
	Code    int             `xml:"kod"`
	Message string          `xml:"komunikat,omitempty"`
	Clients []ClientSummary `xml:"klient"`
	Total   int             `xml:"razem,omitempty"`
	Page    int             `xml:"strona,omitempty"`
	Pages   int             `xml:"stron,omitempty"`
}

// ListProductsRequest represents a request to list products.
type ListProductsRequest struct {
	Page   int    `xml:"strona,omitempty"`
	Limit  int    `xml:"limit,omitempty"`
	Search string `xml:"szukaj,omitempty"`
}

// Product represents a product in a list response.
type Product struct {
	ID          string  `xml:"id"`
	Name        string  `xml:"nazwa"`
	Code        string  `xml:"kod"`
	Unit        string  `xml:"jm"`
	VAT         VATRate `xml:"vat"`
	NetPrice    Amount  `xml:"cena_netto"`
	GrossPrice  Amount  `xml:"cena_brutto"`
	Description string  `xml:"opis"`
	PKWiU       string  `xml:"pkwiu"`
}

// ListProductsResponse represents the API response for product listing.
type ListProductsResponse struct {
	XMLName  xml.Name  `xml:"dokumenty"`
	Code     int       `xml:"kod"`
	Message  string    `xml:"komunikat,omitempty"`
	Products []Product `xml:"produkt"`
	Total    int       `xml:"razem,omitempty"`
	Page     int       `xml:"strona,omitempty"`
	Pages    int       `xml:"stron,omitempty"`
}

// Department represents a department/division.
type Department struct {
	ID   string `xml:"id"`
	Name string `xml:"nazwa"`
}

// ListDepartmentsResponse represents the API response for department listing.
type ListDepartmentsResponse struct {
	XMLName     xml.Name     `xml:"dokument"`
	Code        int          `xml:"kod"`
	Message     string       `xml:"komunikat,omitempty"`
	Departments []Department `xml:"dzialy>dzial"`
}

// Warehouse represents a warehouse.
type Warehouse struct {
	ID   string `xml:"id"`
	Name string `xml:"nazwa"`
}

// ListWarehousesResponse represents the API response for warehouse listing.
type ListWarehousesResponse struct {
	XMLName    xml.Name    `xml:"dokumenty"`
	Code       int         `xml:"kod"`
	Message    string      `xml:"komunikat,omitempty"`
	Warehouses []Warehouse `xml:"magazyn"`
}

// TagResponse represents the API response for tag operations.
type TagResponse struct {
	XMLName xml.Name `xml:"dokument"`
	Code    int      `xml:"kod"`
	Message string   `xml:"komunikat,omitempty"`
}

// InventoryRequest represents a request to get inventory quantities.
type InventoryRequest struct {
	WarehouseID string `xml:"magazyn_id,omitempty"`
	ProductID   string `xml:"produkt_id,omitempty"`
}

// InventoryItem represents an item in inventory.
type InventoryItem struct {
	ProductID   string   `xml:"produkt_id"`
	ProductName string   `xml:"nazwa"`
	ProductCode string   `xml:"kod"`
	Quantity    Quantity `xml:"ilosc"`
	Unit        string   `xml:"jm"`
	WarehouseID string   `xml:"magazyn_id"`
}

// InventoryResponse represents the API response for inventory queries.
type InventoryResponse struct {
	XMLName xml.Name        `xml:"dokumenty"`
	Code    int             `xml:"kod"`
	Message string          `xml:"komunikat,omitempty"`
	Items   []InventoryItem `xml:"produkt"`
}

// GenericResponse represents a generic API response.
type GenericResponse struct {
	XMLName xml.Name `xml:"dokument"`
	Code    int      `xml:"kod"`
	Message string   `xml:"komunikat,omitempty"`
}
