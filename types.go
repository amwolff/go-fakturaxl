package fakturaxl

import "encoding/xml"

// BoolFlag is a boolean value that serializes as 0 (false) or 1 (true) in XML.
// It matches the FakturaXL API's integer flag convention.
type BoolFlag bool

// MarshalXML encodes BoolFlag as 0 or 1.
func (b BoolFlag) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	v := 0
	if b {
		v = 1
	}
	return e.EncodeElement(v, start)
}

// Seller contains the details of the document issuer (sprzedawca).
type Seller struct {
	Name           string `xml:"nazwa"`
	NIP            string `xml:"nip,omitempty"`
	REGON          string `xml:"regon,omitempty"`
	Address        string `xml:"ulica_i_numer,omitempty"`
	Postal         string `xml:"kod_pocztowy,omitempty"`
	City           string `xml:"miejscowosc,omitempty"`
	Country        string `xml:"kraj,omitempty"`
	Phone          string `xml:"telefon,omitempty"`
	Fax            string `xml:"fax,omitempty"`
	Email          string `xml:"email,omitempty"`
	Website        string `xml:"www,omitempty"`
	BankAccount    string `xml:"nr_konta_bankowego,omitempty"`
	AdditionalInfo string `xml:"dodatkowa_informacja,omitempty"`
}

// Buyer contains the details of the document recipient (nabywca).
type Buyer struct {
	Name           string      `xml:"nazwa"`
	FirstName      string      `xml:"imie,omitempty"`
	LastName       string      `xml:"nazwisko,omitempty"`
	NIP            string      `xml:"nip,omitempty"`
	REGON          string      `xml:"regon,omitempty"`
	Address        string      `xml:"ulica_i_numer,omitempty"`
	Postal         string      `xml:"kod_pocztowy,omitempty"`
	City           string      `xml:"miejscowosc,omitempty"`
	Country        string      `xml:"kraj,omitempty"`
	Phone          string      `xml:"telefon,omitempty"`
	Fax            string      `xml:"fax,omitempty"`
	Email          string      `xml:"email,omitempty"`
	Website        string      `xml:"www,omitempty"`
	AdditionalInfo string      `xml:"dodatkowa_informacja,omitempty"`
	Type           BuyerType   `xml:"firma_lub_osoba_prywatna,omitempty"`
	AccountType    AccountType `xml:"rodzaj_konta,omitempty"`
	ClientID       int64       `xml:"klient_id,omitempty"`
}

// Recipient is the optional physical delivery address when it differs from the buyer's registered address (odbiorca).
type Recipient struct {
	Name    string `xml:"nazwa,omitempty"`
	Address string `xml:"ulica_i_numer,omitempty"`
	Postal  string `xml:"kod_pocztowy,omitempty"`
	City    string `xml:"miejscowosc,omitempty"`
	Country string `xml:"kraj,omitempty"`
	Phone   string `xml:"telefon,omitempty"`
	Email   string `xml:"email,omitempty"`
}

// InvoiceItem represents a single line entry on an invoice (faktura_pozycje).
// It is also reused for corrective invoice before/after positions.
// The parent struct controls the XML element name via its field tags.
type InvoiceItem struct {
	Name           string      `xml:"nazwa"`
	Quantity       float64     `xml:"ilosc"`
	Unit           string      `xml:"jm"`
	VATRate        string      `xml:"vat"`
	NetValue       float64     `xml:"wartosc_netto,omitempty"`
	GrossValue     float64     `xml:"wartosc_brutto,omitempty"`
	UnitNetPrice   float64     `xml:"cena_netto,omitempty"`
	UnitGrossPrice float64     `xml:"cena_brutto,omitempty"`
	PKWiU          string      `xml:"pkwiu,omitempty"`
	GTU            GTUSymbol   `xml:"symbol_gtu,omitempty"`
	ProductCode    string      `xml:"kod_produktu,omitempty"`
	ProductID      int64       `xml:"produkt_id,omitempty"`
	WarehouseID    int64       `xml:"magazyn_id,omitempty"`
	Discount       float64     `xml:"rabat,omitempty"`
	Description    string      `xml:"opis,omitempty"`
	ProductType    ProductType `xml:"rodzaj_produktu,omitempty"`
}

// Payment records a single installment or partial payment against a document.
type Payment struct {
	Amount float64       `xml:"kwota"`
	Date   string        `xml:"data"`
	Method PaymentMethod `xml:"rodzaj_platnosci,omitempty"`
}

// Correction holds the metadata linking a corrective invoice to the original document it amends.
type Correction struct {
	CorrectedDocumentID int64  `xml:"id_faktury_korygowanej"`
	Reason              string `xml:"przyczyna_korekty,omitempty"`
	IncorrectText       string `xml:"tresc_korygowana,omitempty"`
	CorrectText         string `xml:"tresc_prawidlowa,omitempty"`
}

// Pagination carries the paging metadata returned by list endpoints.
type Pagination struct {
	CurrentPage int `xml:"strona_nr"`
	TotalPages  int `xml:"strony"`
	TotalItems  int `xml:"razem"`
	PerPage     int `xml:"ilosc_na_stronie"`
}

// --------------------------------------------------------------------------
// Request types
// --------------------------------------------------------------------------

// GetDocumentRequest is the payload for dokument_odczytaj.php.
type GetDocumentRequest struct {
	apiCredential
	DocumentID int64 `xml:"dokument_id"`
}

// CreateDocumentRequest is the payload for dokument_dodaj.php.
//
// Required fields: DocumentType, IssueDate, PaymentMethod, Buyer (with Name).
// All other fields are optional and use the API's defaults when omitted.
type CreateDocumentRequest struct {
	apiCredential

	// Document identification.
	DocumentType   DocumentType `xml:"typ_faktury"`
	DocumentNumber string       `xml:"numer_faktury,omitempty"`

	// Dates (format: YYYY-MM-DD).
	IssueDate string `xml:"data_wystawienia"`
	SaleDate  string `xml:"data_sprzedazy,omitempty"`

	// Payment.
	PaymentMethod PaymentMethod `xml:"rodzaj_platnosci"`
	PaymentDays   int           `xml:"termin_platnosci_ilosc,omitempty"`
	PaymentDate   string        `xml:"termin_platnosci_data,omitempty"`
	PaymentStatus PaymentStatus `xml:"status,omitempty"`

	// Calculation base (net vs gross pricing).
	SumMethod SumMethod `xml:"obliczaj_sume_wartosci_faktury_wg,omitempty"`

	// Currency.
	Currency           string             `xml:"waluta,omitempty"`
	ExchangeRate       float64            `xml:"kurs,omitempty"`
	CurrencyConversion CurrencyConversion `xml:"kurs_waluta,omitempty"`

	// Document settings.
	Language Language `xml:"jezyk,omitempty"`
	Template Template `xml:"szablon,omitempty"`
	Notes    string   `xml:"uwagi,omitempty"`

	// Department.
	DepartmentID int64 `xml:"id_dzialy_firmy,omitempty"`

	// Parties.
	Buyer     Buyer      `xml:"nabywca"`
	Seller    *Seller    `xml:"sprzedawca,omitempty"`
	Recipient *Recipient `xml:"odbiorca,omitempty"`

	// Standard invoice items.
	Items []InvoiceItem `xml:"faktura_pozycje"`

	// Corrective invoice reference and items.
	Correction  *Correction   `xml:"korekta,omitempty"`
	ItemsBefore []InvoiceItem `xml:"faktura_pozycje_bylo"`
	ItemsAfter  []InvoiceItem `xml:"faktura_pozycje_powinno_byc"`

	// Related document IDs (for advance/final invoice linkage).
	RelatedDocumentIDs []int64 `xml:"dokument_rel_id"`

	// Classification codes.
	Tags       []string    `xml:"tagi"`
	JPKV7Codes []JPKV7Code `xml:"JPK_V7"`

	// Email delivery after creation.
	SendEmail BoolFlag `xml:"wyslij_dokument_do_klienta_emailem,omitempty"`

	// KSeF submission role.
	KSeFRole KSeFRole `xml:"ksef_rola,omitempty"`

	// Warehouse document generation.
	CreateWarehouseDoc WarehouseDocCreation `xml:"automatyczne_tworzenie_dokumentu_magazynowego,omitempty"`
	WarehouseID        int64                `xml:"magazyn_id,omitempty"`

	// OSS (One-Stop Shop) VAT procedure.
	VATOSSProcedure      int          `xml:"procedura_vat_oss,omitempty"`
	OSSSaleType          OSSSaleType  `xml:"oss_typ_sprzedazy,omitempty"`
	OSSShipCountry       string       `xml:"oss_kraj_wysylki,omitempty"`
	OSSProof1            OSSProofType `xml:"oss_dowod_potwierdzajacy_1,omitempty"`
	OSSProof1Description string       `xml:"oss_dowod_potwierdzajacy_1_opis,omitempty"`
	OSSProof2            OSSProofType `xml:"oss_dowod_potwierdzajacy_2,omitempty"`
	OSSProof2Description string       `xml:"oss_dowod_potwierdzajacy_2_opis,omitempty"`

	// Margin invoice scheme.
	MarginType MarginType `xml:"typ_marzy,omitempty"`

	// Document subtype.
	DocumentSubtype DocumentSubtype `xml:"typ_faktur_podtyp,omitempty"`

	// Account type (seller/buyer profile source).
	AccountType AccountType `xml:"typ_konta,omitempty"`

	// Unit price base.
	UnitPriceBase UnitPriceBase `xml:"baza_ceny_jednostkowej,omitempty"`
}

// GetPDFByIDRequest is the payload for the POST variant pdf_p.php.
// It returns a base64-encoded PDF in the response body.
type GetPDFByIDRequest struct {
	apiCredential
	DocumentID int64 `xml:"dokument_id"`
}

// SendEmailRequest is the payload for wyslanie_faktury_do_klienta_emailem.php.
type SendEmailRequest struct {
	apiCredential
	DocumentID int64    `xml:"dokument_id"`
	AttachPDF  BoolFlag `xml:"zalacz_pdf,omitempty"`
}

// DeleteDocumentRequest is the payload for dokument_del.php.
type DeleteDocumentRequest struct {
	apiCredential
	DocumentID int64 `xml:"dokument_id"`
}

// SendToKSeFRequest is the payload for dokument_ksef_wyslanie.php.
type SendToKSeFRequest struct {
	apiCredential
	DocumentID int64 `xml:"dokument_id"`
}

// ListDocumentsRequest is the payload for lista_dokumentow.php.
// All filter fields are optional; omit them to retrieve all documents.
type ListDocumentsRequest struct {
	apiCredential
	DateFrom     string        `xml:"data_od,omitempty"`
	DateTo       string        `xml:"data_do,omitempty"`
	UpdatedFrom  string        `xml:"data_modyfikacji_od,omitempty"`
	UpdatedTo    string        `xml:"data_modyfikacji_do,omitempty"`
	CreatedFrom  string        `xml:"data_dodania_od,omitempty"`
	CreatedTo    string        `xml:"data_dodania_do,omitempty"`
	DepartmentID int64         `xml:"id_dzialy_firmy,omitempty"`
	DocumentType DocumentType  `xml:"typ_faktury,omitempty"`
	Status       PaymentStatus `xml:"status,omitempty"`
	Page         int           `xml:"strona,omitempty"`
	PerPage      int           `xml:"ilosc_na_stronie,omitempty"`
}

// ListDepartmentsRequest is the payload for dokument_lista_dzialow.php.
type ListDepartmentsRequest struct{ apiCredential }

// ListWarehousesRequest is the payload for lista_magazynow.php.
type ListWarehousesRequest struct{ apiCredential }

// ListProductsRequest is the payload for lista_produktow.php.
type ListProductsRequest struct {
	apiCredential
	UpdatedFrom string `xml:"data_modyfikacji_od,omitempty"`
	CreatedFrom string `xml:"data_dodania_od,omitempty"`
	CreatedTo   string `xml:"data_dodania_do,omitempty"`
	Page        int    `xml:"strona,omitempty"`
	PerPage     int    `xml:"ilosc_na_stronie,omitempty"`
}

// ListProductQuantitiesRequest is the payload for ilosc_produktow_w_magazynie.php.
type ListProductQuantitiesRequest struct {
	apiCredential
	ChangedFrom string `xml:"data_zmiany_od,omitempty"`
	Page        int    `xml:"strona,omitempty"`
	PerPage     int    `xml:"ilosc_na_stronie,omitempty"`
}

// ListClientsRequest is the payload for lista_klientow.php.
type ListClientsRequest struct {
	apiCredential
	UpdatedFrom string `xml:"data_modyfikacji_od,omitempty"`
	CreatedFrom string `xml:"data_dodania_od,omitempty"`
	CreatedTo   string `xml:"data_dodania_do,omitempty"`
	Page        int    `xml:"strona,omitempty"`
	PerPage     int    `xml:"ilosc_na_stronie,omitempty"`
}

// ChangeStatusRequest is the payload for dokument_edycja.php.
type ChangeStatusRequest struct {
	apiCredential
	DocumentID    int64         `xml:"dokument_id"`
	Status        PaymentStatus `xml:"status"`
	PaymentDate   string        `xml:"data_platnosci,omitempty"`
	PaymentMethod PaymentMethod `xml:"rodzaj_platnosci,omitempty"`
	Payments      []Payment     `xml:"platnosc"`
}

// AddTagsRequest is the payload for tagi_dodawanie.php.
type AddTagsRequest struct {
	apiCredential
	DocumentID int64    `xml:"dokument_id"`
	Tags       []string `xml:"tag"`
}

// RemoveTagsRequest is the payload for tagi_kasowanie.php.
type RemoveTagsRequest struct {
	apiCredential
	DocumentID int64    `xml:"dokument_id"`
	Tags       []string `xml:"tag"`
}

// --------------------------------------------------------------------------
// Response types
// --------------------------------------------------------------------------

// Document is the full document representation returned by GetDocument.
type Document struct {
	// Response metadata (present on all responses).
	Code    ResponseCode `xml:"kod"`
	Message string       `xml:"komunikat,omitempty"`

	// Document identification.
	DocumentID     int64        `xml:"dokument_id"`
	DocumentNumber string       `xml:"numer_faktury"`
	DocumentType   DocumentType `xml:"typ_faktury"`
	UniqueCode     string       `xml:"kod_unikatowy,omitempty"`

	// Dates.
	IssueDate  string `xml:"data_wystawienia"`
	SaleDate   string `xml:"data_sprzedazy,omitempty"`
	PaymentDue string `xml:"termin_platnosci_data,omitempty"`

	// Payment.
	PaymentMethod PaymentMethod `xml:"rodzaj_platnosci"`
	PaymentStatus PaymentStatus `xml:"status"`
	PaidAmount    float64       `xml:"zaplacono,omitempty"`

	// Financial totals.
	NetValue   float64 `xml:"wartosc_netto"`
	VATValue   float64 `xml:"wartosc_vat"`
	GrossValue float64 `xml:"wartosc_brutto"`

	// Currency.
	Currency     string  `xml:"waluta,omitempty"`
	ExchangeRate float64 `xml:"kurs,omitempty"`

	// Parties.
	Seller    Seller    `xml:"sprzedawca"`
	Buyer     Buyer     `xml:"nabywca"`
	Recipient Recipient `xml:"odbiorca"`

	// Line items.
	Items []InvoiceItem `xml:"faktura_pozycje"`

	// Correction details (populated for corrective invoices).
	CorrectedDocumentID     int64  `xml:"id_faktury_korygowanej,omitempty"`
	CorrectedDocumentNumber string `xml:"numer_faktury_korygowanej,omitempty"`
	CorrectionReason        string `xml:"przyczyna_korekty,omitempty"`
	IncorrectText           string `xml:"tresc_korygowana,omitempty"`
	CorrectText             string `xml:"tresc_prawidlowa,omitempty"`

	// KSeF (National e-Invoice System) data.
	KSeFNumber string     `xml:"numer_ksef,omitempty"`
	KSeFDate   string     `xml:"data_nadania_numeru,omitempty"`
	KSeFStatus KSeFStatus `xml:"ksef_status,omitempty"`

	// Classification.
	Tags       []string    `xml:"tagi"`
	JPKV7Codes []JPKV7Code `xml:"JPK_V7"`

	// Department.
	DepartmentID int64 `xml:"id_dzialy_firmy,omitempty"`

	// Settings.
	Language Language `xml:"jezyk,omitempty"`
	Template Template `xml:"szablon,omitempty"`
	Notes    string   `xml:"uwagi,omitempty"`
}

// CreateDocumentResponse holds the identifiers assigned to a newly created document.
type CreateDocumentResponse struct {
	Code           ResponseCode `xml:"kod"`
	Message        string       `xml:"komunikat,omitempty"`
	DocumentID     int64        `xml:"dokument_id"`
	DocumentNumber string       `xml:"dokument_nr"`
	UniqueCode     string       `xml:"kod_unikatowy,omitempty"`
}

// PDFResponse wraps the raw PDF bytes returned by GetPDF or GetPDFByID.
type PDFResponse struct {
	PDF []byte
}

// DocumentSummary is a single row within a ListDocumentsResponse.
type DocumentSummary struct {
	DocumentID     int64         `xml:"dokument_id"`
	DocumentNumber string        `xml:"numer_faktury"`
	DocumentType   DocumentType  `xml:"typ_faktury"`
	IssueDate      string        `xml:"data_wystawienia"`
	GrossValue     float64       `xml:"wartosc_brutto"`
	PaymentStatus  PaymentStatus `xml:"status"`
	BuyerName      string        `xml:"nabywca_nazwa"`
	BuyerNIP       string        `xml:"nabywca_nip,omitempty"`
	Currency       string        `xml:"waluta,omitempty"`
	UniqueCode     string        `xml:"kod_unikatowy,omitempty"`
}

// ListDocumentsResponse is the response from lista_dokumentow.php.
type ListDocumentsResponse struct {
	Code      ResponseCode      `xml:"kod"`
	Message   string            `xml:"komunikat,omitempty"`
	Documents []DocumentSummary `xml:"dokument"`
	Pagination
}

// Department represents a single business department returned by ListDepartments.
type Department struct {
	DepartmentID int64  `xml:"dzial_id"`
	Name         string `xml:"nazwa"`
	NIP          string `xml:"nip,omitempty"`
	Address      string `xml:"ulica_i_numer,omitempty"`
	Postal       string `xml:"kod_pocztowy,omitempty"`
	City         string `xml:"miejscowosc,omitempty"`
	Country      string `xml:"kraj,omitempty"`
	Email        string `xml:"email,omitempty"`
	Phone        string `xml:"telefon,omitempty"`
	BankAccount  string `xml:"nr_konta_bankowego,omitempty"`
}

// ListDepartmentsResponse is the response from dokument_lista_dzialow.php.
type ListDepartmentsResponse struct {
	Code        ResponseCode `xml:"kod"`
	Message     string       `xml:"komunikat,omitempty"`
	Departments []Department `xml:"dzial"`
}

// Warehouse represents a single warehouse entry returned by ListWarehouses.
type Warehouse struct {
	WarehouseID int64  `xml:"magazyn_id"`
	Name        string `xml:"nazwa"`
	Description string `xml:"opis,omitempty"`
}

// ListWarehousesResponse is the response from lista_magazynow.php.
type ListWarehousesResponse struct {
	Code       ResponseCode `xml:"kod"`
	Message    string       `xml:"komunikat,omitempty"`
	Warehouses []Warehouse  `xml:"magazyn"`
}

// Product represents a single product/service record returned by ListProducts.
type Product struct {
	ProductID    int64       `xml:"produkt_id"`
	Name         string      `xml:"nazwa"`
	Code         string      `xml:"kod_produktu,omitempty"`
	Unit         string      `xml:"jm,omitempty"`
	VATRate      string      `xml:"vat,omitempty"`
	NetPrice     float64     `xml:"cena_netto,omitempty"`
	GrossPrice   float64     `xml:"cena_brutto,omitempty"`
	Type         ProductType `xml:"typ_produktu,omitempty"`
	PKWiU        string      `xml:"pkwiu,omitempty"`
	GTU          GTUSymbol   `xml:"symbol_gtu,omitempty"`
	Description  string      `xml:"opis,omitempty"`
	CreatedDate  string      `xml:"data_dodania,omitempty"`
	ModifiedDate string      `xml:"data_modyfikacji,omitempty"`
}

// ListProductsResponse is the response from lista_produktow.php.
type ListProductsResponse struct {
	Code     ResponseCode `xml:"kod"`
	Message  string       `xml:"komunikat,omitempty"`
	Products []Product    `xml:"produkt"`
	Pagination
}

// ProductQuantity holds the stock count for a product in a specific warehouse.
type ProductQuantity struct {
	ProductID    int64   `xml:"produkt_id"`
	WarehouseID  int64   `xml:"magazyn_id"`
	Quantity     float64 `xml:"ilosc"`
	ModifiedDate string  `xml:"data_modyfikacji,omitempty"`
}

// ListProductQuantitiesResponse is the response from ilosc_produktow_w_magazynie.php.
type ListProductQuantitiesResponse struct {
	Code       ResponseCode      `xml:"kod"`
	Message    string            `xml:"komunikat,omitempty"`
	Quantities []ProductQuantity `xml:"produkt"`
	Pagination
}

// Counterparty represents a client/customer record returned by ListClients.
type Counterparty struct {
	ClientID     int64     `xml:"klient_id"`
	Name         string    `xml:"nazwa"`
	NIP          string    `xml:"nip,omitempty"`
	REGON        string    `xml:"regon,omitempty"`
	Address      string    `xml:"ulica_i_numer,omitempty"`
	Postal       string    `xml:"kod_pocztowy,omitempty"`
	City         string    `xml:"miejscowosc,omitempty"`
	Country      string    `xml:"kraj,omitempty"`
	Phone        string    `xml:"telefon,omitempty"`
	Email        string    `xml:"email,omitempty"`
	Type         BuyerType `xml:"firma_lub_osoba_prywatna,omitempty"`
	CreatedDate  string    `xml:"data_dodania,omitempty"`
	ModifiedDate string    `xml:"data_modyfikacji,omitempty"`
}

// ListClientsResponse is the response from lista_klientow.php.
type ListClientsResponse struct {
	Code    ResponseCode   `xml:"kod"`
	Message string         `xml:"komunikat,omitempty"`
	Clients []Counterparty `xml:"klient"`
	Pagination
}

// ChangeStatusResponse is the response from dokument_edycja.php.
type ChangeStatusResponse struct {
	Code       ResponseCode  `xml:"kod"`
	Message    string        `xml:"komunikat,omitempty"`
	Status     PaymentStatus `xml:"status"`
	PaidAmount float64       `xml:"zaplacono,omitempty"`
}

// pdfPostResponse is the internal response type for pdf_p.php.
// It returns the PDF as a base64-encoded string in the <pdf> element.
type pdfPostResponse struct {
	Code    ResponseCode `xml:"kod"`
	Message string       `xml:"komunikat,omitempty"`
	PDF     string       `xml:"pdf"`
}
