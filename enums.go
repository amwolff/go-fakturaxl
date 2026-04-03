package fakturaxl

// DocumentType identifies the kind of document issued through the API.
type DocumentType int

const (
	// DocumentTypeVATInvoice is a standard VAT invoice (faktura VAT).
	DocumentTypeVATInvoice DocumentType = 0
	// DocumentTypeProforma is a proforma invoice.
	DocumentTypeProforma DocumentType = 1
	// DocumentTypeCashMethod is an invoice using the cash accounting method.
	DocumentTypeCashMethod DocumentType = 2
	// DocumentTypeFinalInvoice is a final invoice referencing advance invoices.
	DocumentTypeFinalInvoice DocumentType = 3
	// DocumentTypeCorrectiveInvoice is a corrective (credit/debit note) invoice.
	DocumentTypeCorrectiveInvoice DocumentType = 4
	// DocumentTypeMarginInvoice is a VAT margin invoice.
	DocumentTypeMarginInvoice DocumentType = 5
	// DocumentTypeReceipt is a receipt (paragon).
	DocumentTypeReceipt DocumentType = 6
	// DocumentTypeOrder is a purchase/sales order.
	DocumentTypeOrder DocumentType = 7
	// DocumentTypeKPPayment is a KP cash receipt voucher.
	DocumentTypeKPPayment DocumentType = 9
	// DocumentTypeKWPayment is a KW cash disbursement voucher.
	DocumentTypeKWPayment DocumentType = 10
	// DocumentTypeAdvanceInvoice is an advance (prepayment) invoice.
	DocumentTypeAdvanceInvoice DocumentType = 11
	// DocumentTypeTill is a till/POS document.
	DocumentTypeTill DocumentType = 14
	// DocumentTypeInternalProof is an internal accounting proof.
	DocumentTypeInternalProof DocumentType = 21
	// DocumentTypeWDTInvoice is a WDT intra-community supply invoice.
	DocumentTypeWDTInvoice DocumentType = 22
	// DocumentTypeExportInvoice is an export invoice.
	DocumentTypeExportInvoice DocumentType = 23
	// DocumentTypeExportServices is an export-of-services invoice.
	DocumentTypeExportServices DocumentType = 24
	// DocumentTypeExportServicesVATUE is an export-of-services invoice with VAT
	// in the country of the EU buyer.
	DocumentTypeExportServicesVATUE DocumentType = 25
	// DocumentTypeImportServicesVATUE is an import-of-services invoice with VAT
	// settled in the EU.
	DocumentTypeImportServicesVATUE DocumentType = 29
	// DocumentTypeWZWarehouse is a WZ warehouse release document.
	DocumentTypeWZWarehouse DocumentType = 30
	// DocumentTypePZWarehouse is a PZ warehouse receipt document.
	DocumentTypePZWarehouse DocumentType = 31
	// DocumentTypePWWarehouse is a PW internal warehouse production document.
	DocumentTypePWWarehouse DocumentType = 34
	// DocumentTypeCorrectiveToTill is a corrective document for a till receipt.
	DocumentTypeCorrectiveToTill DocumentType = 36
)

// DocumentSubtype distinguishes fiscal from non-fiscal variants of a document.
type DocumentSubtype int

const (
	// DocumentSubtypeNonFiscal is the non-fiscal document subtype.
	DocumentSubtypeNonFiscal DocumentSubtype = 0
	// DocumentSubtypeFiscal is the fiscal document subtype.
	DocumentSubtypeFiscal DocumentSubtype = 1
)

// SumMethod controls how the invoice total is computed from line items.
type SumMethod int

const (
	// SumMethodByNetVATGross sums net, VAT, and gross values independently.
	SumMethodByNetVATGross SumMethod = 0
	// SumMethodByGross derives net and VAT from the gross amount.
	SumMethodByGross SumMethod = 1
	// SumMethodByNet derives VAT and gross from the net amount.
	SumMethodByNet SumMethod = 2
)

// PaymentMethod is the string identifier for the payment form used on an invoice.
// The values are Polish names as required by the API.
type PaymentMethod string

const (
	// PaymentMethodTransfer is a bank transfer (przelew).
	PaymentMethodTransfer PaymentMethod = "Przelew"
	// PaymentMethodCash is a cash payment (gotówka).
	PaymentMethodCash PaymentMethod = "Gotówka"
	// PaymentMethodCard is a payment card (karta płatnicza).
	PaymentMethodCard PaymentMethod = "Karta płatnicza"
	// PaymentMethodBarter is a barter exchange.
	PaymentMethodBarter PaymentMethod = "Barter"
	// PaymentMethodBLIK is a BLIK mobile payment.
	PaymentMethodBLIK PaymentMethod = "BLIK"
	// PaymentMethodCheck is a check payment.
	PaymentMethodCheck PaymentMethod = "Czek"
	// PaymentMethodDotPay is a DotPay online payment.
	PaymentMethodDotPay PaymentMethod = "DotPay"
	// PaymentMethodCompensation is an offset/compensation payment (kompensata).
	PaymentMethodCompensation PaymentMethod = "Kompensata"
	// PaymentMethodCOD is cash on delivery (opłata za pobraniem).
	PaymentMethodCOD PaymentMethod = "Opłata za pobraniem"
	// PaymentMethodPayPal is a PayPal payment.
	PaymentMethodPayPal PaymentMethod = "PayPal"
	// PaymentMethodPayU is a PayU online payment.
	PaymentMethodPayU PaymentMethod = "PayU"
	// PaymentMethodElectronicPayment is a generic electronic payment (płatność elektroniczna).
	PaymentMethodElectronicPayment PaymentMethod = "Płatność elektroniczna"
	// PaymentMethodPrzelewy24 is a Przelewy24 online payment.
	PaymentMethodPrzelewy24 PaymentMethod = "Przelewy24"
)

// DocumentCategory indicates whether a document represents revenue or cost.
type DocumentCategory int

const (
	// DocumentCategoryRevenue marks a document as a revenue (income) entry.
	DocumentCategoryRevenue DocumentCategory = 1
	// DocumentCategoryCost marks a document as a cost (expense) entry.
	DocumentCategoryCost DocumentCategory = 2
)

// PaymentStatus represents the current payment state of a document.
type PaymentStatus int

const (
	// PaymentStatusUnpaid indicates the document has no recorded payment.
	PaymentStatusUnpaid PaymentStatus = 0
	// PaymentStatusPartiallyPaid indicates the document has been partially paid.
	PaymentStatusPartiallyPaid PaymentStatus = 1
	// PaymentStatusPaid indicates the document has been fully paid.
	PaymentStatusPaid PaymentStatus = 2
)

// KSeFStatus reflects the National e-Invoice System (KSeF) processing state.
type KSeFStatus int

const (
	// KSeFStatusPending means the submission to KSeF is awaiting processing.
	KSeFStatusPending KSeFStatus = 0
	// KSeFStatusAssigned means KSeF has accepted and assigned a reference number.
	KSeFStatusAssigned KSeFStatus = 1
	// KSeFStatusError means the KSeF submission was rejected.
	KSeFStatusError KSeFStatus = 2
)

// Language selects the language used when generating PDF documents.
type Language int

const (
	// LanguagePolish generates the PDF in Polish only.
	LanguagePolish Language = 0
	// LanguageEnglish generates the PDF in English only.
	LanguageEnglish Language = 1
	// LanguagePolishEnglish generates a bilingual Polish–English PDF.
	LanguagePolishEnglish Language = 2
	// LanguageGerman generates the PDF in German.
	LanguageGerman Language = 3
	// LanguageFrench generates the PDF in French.
	LanguageFrench Language = 4
	// LanguageSpanish generates the PDF in Spanish.
	LanguageSpanish Language = 5
	// LanguageCzech generates the PDF in Czech.
	LanguageCzech Language = 6
	// LanguageSlovak generates the PDF in Slovak.
	LanguageSlovak Language = 7
	// LanguageRussian generates the PDF in Russian.
	LanguageRussian Language = 8
	// LanguageUkrainian generates the PDF in Ukrainian.
	LanguageUkrainian Language = 9
)

// Template selects the PDF layout template for a document.
type Template int

const (
	// TemplateBasic is the default PDF layout template.
	TemplateBasic Template = 0
	// TemplateSimple is a simplified PDF layout.
	TemplateSimple Template = 1
	// TemplateEconomic is a compact, economical PDF layout.
	TemplateEconomic Template = 2
)

// WarehouseDocCreation controls automatic warehouse document generation.
type WarehouseDocCreation int

const (
	// WarehouseDocCreationNo suppresses automatic warehouse document generation.
	WarehouseDocCreationNo WarehouseDocCreation = 0
	// WarehouseDocCreationYes triggers automatic warehouse document generation.
	WarehouseDocCreationYes WarehouseDocCreation = 1
)

// CurrencyConversion selects the exchange-rate source for foreign-currency invoices.
type CurrencyConversion int

const (
	// CurrencyConversionNBP uses the National Bank of Poland mid-rate.
	CurrencyConversionNBP CurrencyConversion = 1
	// CurrencyConversionCustom uses a manually specified exchange rate.
	CurrencyConversionCustom CurrencyConversion = 2
	// CurrencyConversionECB uses the European Central Bank rate.
	CurrencyConversionECB CurrencyConversion = 3
)

// ProductType restricts which transaction direction (sold / bought / both) a product record is used for.
type ProductType int

const (
	// ProductTypeSoldAndBought makes the product available for both sales and purchases.
	ProductTypeSoldAndBought ProductType = 0
	// ProductTypeSold restricts the product to sales only.
	ProductTypeSold ProductType = 1
	// ProductTypeBought restricts the product to purchases only.
	ProductTypeBought ProductType = 2
)

// GTUSymbol is the Goods and Transport Unit classification for JPK_V7 reports.
type GTUSymbol int

const (
	// GTUSymbolNone means no GTU classification applies to the item.
	GTUSymbolNone GTUSymbol = 0
	// GTUSymbolGTU01 covers alcoholic beverages.
	GTUSymbolGTU01 GTUSymbol = 1
	// GTUSymbolGTU02 covers petroleum fuels and lubricants.
	GTUSymbolGTU02 GTUSymbol = 2
	// GTUSymbolGTU03 covers heating oil and lubricating oils.
	GTUSymbolGTU03 GTUSymbol = 3
	// GTUSymbolGTU04 covers tobacco products.
	GTUSymbolGTU04 GTUSymbol = 4
	// GTUSymbolGTU05 covers waste and scrap.
	GTUSymbolGTU05 GTUSymbol = 5
	// GTUSymbolGTU06 covers electronic devices.
	GTUSymbolGTU06 GTUSymbol = 6
	// GTUSymbolGTU07 covers vehicles and vehicle parts.
	GTUSymbolGTU07 GTUSymbol = 7
	// GTUSymbolGTU08 covers precious metals.
	GTUSymbolGTU08 GTUSymbol = 8
	// GTUSymbolGTU09 covers drugs and pharmaceuticals.
	GTUSymbolGTU09 GTUSymbol = 9
	// GTUSymbolGTU10 covers buildings and structures.
	GTUSymbolGTU10 GTUSymbol = 10
	// GTUSymbolGTU11 covers greenhouse gas emission allowances.
	GTUSymbolGTU11 GTUSymbol = 11
	// GTUSymbolGTU12 covers high-value services.
	GTUSymbolGTU12 GTUSymbol = 12
	// GTUSymbolGTU13 covers transportation and warehouse services.
	GTUSymbolGTU13 GTUSymbol = 13
)

// BuyerType distinguishes company (default) from natural-person buyers.
type BuyerType int

const (
	// BuyerTypeCompany is the default: buyer is a legal entity.
	BuyerTypeCompany BuyerType = 0
	// BuyerTypeIndividual means the buyer is a natural person.
	BuyerTypeIndividual BuyerType = 1
)

// UnitPriceBase selects whether item prices are specified as net or gross amounts.
type UnitPriceBase int

const (
	// UnitPriceBaseNet means item prices are entered as net (before VAT) amounts.
	UnitPriceBaseNet UnitPriceBase = 0
	// UnitPriceBaseGross means item prices are entered as gross (VAT-inclusive) amounts.
	UnitPriceBaseGross UnitPriceBase = 1
)

// OSSProofType specifies the type of evidence used to determine the customer's EU member state for OSS VAT purposes.
type OSSProofType int

const (
	// OSSProofTypeIPAddress uses the customer's IP address as location proof.
	OSSProofTypeIPAddress OSSProofType = 1
	// OSSProofTypeInvoiceAddress uses the invoice billing address as proof.
	OSSProofTypeInvoiceAddress OSSProofType = 2
	// OSSProofTypePaymentCard uses the payment card's country as proof.
	OSSProofTypePaymentCard OSSProofType = 3
	// OSSProofTypeBankAccount uses the bank account's country as proof.
	OSSProofTypeBankAccount OSSProofType = 4
	// OSSProofTypePhone uses the customer's phone number country code as proof.
	OSSProofTypePhone OSSProofType = 5
	// OSSProofTypeOther covers any other location proof.
	OSSProofTypeOther OSSProofType = 6
)

// OSSSaleType distinguishes services from goods for OSS reporting.
type OSSSaleType int

const (
	// OSSSaleTypeServices applies to electronically-supplied and similar services.
	OSSSaleTypeServices OSSSaleType = 0
	// OSSSaleTypeGoods applies to physical goods shipped to EU consumers.
	OSSSaleTypeGoods OSSSaleType = 1
)

// MarginType identifies the special-procedure margin scheme applied to an invoice.
type MarginType int

const (
	// MarginTypeTravelAgency applies the travel-agency margin scheme.
	MarginTypeTravelAgency MarginType = 1
	// MarginTypeUsedGoods applies the second-hand goods margin scheme.
	MarginTypeUsedGoods MarginType = 2
	// MarginTypeArtWorks applies the works-of-art margin scheme.
	MarginTypeArtWorks MarginType = 3
	// MarginTypeCollectibles applies the collectors' items and antiques margin scheme.
	MarginTypeCollectibles MarginType = 4
)

// KSeFRole specifies the role of the counterparty in a KSeF document submission.
type KSeFRole int

const (
	// KSeFRoleNone means no explicit KSeF role is assigned.
	KSeFRoleNone KSeFRole = 0
	// KSeFRoleRecipient is the invoice recipient role.
	KSeFRoleRecipient KSeFRole = 2
	// KSeFRoleInvoiceIssuer is the entity issuing the invoice on behalf of another.
	KSeFRoleInvoiceIssuer KSeFRole = 5
	// KSeFRolePayer is the entity responsible for payment.
	KSeFRolePayer KSeFRole = 6
	// KSeFRoleJSTIssuer is a local government unit (JST) acting as issuer.
	KSeFRoleJSTIssuer KSeFRole = 7
	// KSeFRoleJSTRecipient is a local government unit (JST) acting as recipient.
	KSeFRoleJSTRecipient KSeFRole = 8
	// KSeFRoleVATGroupRecipient is a VAT group acting as recipient.
	KSeFRoleVATGroupRecipient KSeFRole = 10
	// KSeFRoleEmployee is an employee of the issuing entity.
	KSeFRoleEmployee KSeFRole = 11
)

// AccountType controls which party fields (seller / buyer / both) are populated from the account profile.
type AccountType int

const (
	// AccountTypeSellerAndBuyer populates both seller and buyer fields from the account profile.
	AccountTypeSellerAndBuyer AccountType = 0
	// AccountTypeSeller populates only the seller fields from the account profile.
	AccountTypeSeller AccountType = 1
	// AccountTypeBuyer populates only the buyer fields from the account profile.
	AccountTypeBuyer AccountType = 2
)

// JPKV7Code is the SAF-T (JPK_V7) procedure or transaction code.
// It must be included in the uniform control file submitted to the Polish tax authority.
type JPKV7Code string

const (
	// JPKV7CodeMPP – split payment mechanism (mechanizm podzielonej płatności).
	JPKV7CodeMPP JPKV7Code = "MPP"
	// JPKV7CodeIMP – import.
	JPKV7CodeIMP JPKV7Code = "IMP"
	// JPKV7CodeSW – distance sales of goods.
	JPKV7CodeSW JPKV7Code = "SW"
	// JPKV7CodeEE – electronic services.
	JPKV7CodeEE JPKV7Code = "EE"
	// JPKV7CodeTP – related parties transaction.
	JPKV7CodeTP JPKV7Code = "TP"
	// JPKV7CodeTTWNT – intra-community acquisition via triangular transaction.
	JPKV7CodeTTWNT JPKV7Code = "TT_WNT"
	// JPKV7CodeTTD – delivery via triangular transaction.
	JPKV7CodeTTD JPKV7Code = "TT_D"
	// JPKV7CodeMRT – tourist margin scheme.
	JPKV7CodeMRT JPKV7Code = "MR_T"
	// JPKV7CodeMRUZ – second-hand goods margin scheme.
	JPKV7CodeMRUZ JPKV7Code = "MR_UZ"
	// JPKV7CodeI42 – customs procedure 42.
	JPKV7CodeI42 JPKV7Code = "I_42"
	// JPKV7CodeI63 – customs procedure 63.
	JPKV7CodeI63 JPKV7Code = "I_63"
	// JPKV7CodeBSPV – transfer of a voucher (single-purpose).
	JPKV7CodeBSPV JPKV7Code = "B_SPV"
	// JPKV7CodeBSPVDostawa – delivery covered by a single-purpose voucher.
	JPKV7CodeBSPVDostawa JPKV7Code = "B_SPV_DOSTAWA"
	// JPKV7CodeBMPVProwizja – brokerage fee for a multi-purpose voucher.
	JPKV7CodeBMPVProwizja JPKV7Code = "B_MPV_PROWIZJA"
	// JPKV7CodeMK – cash accounting method.
	JPKV7CodeMK JPKV7Code = "MK"
	// JPKV7CodeWEW – internal document.
	JPKV7CodeWEW JPKV7Code = "WEW"
	// JPKV7CodeFP – receipt-based invoice.
	JPKV7CodeFP JPKV7Code = "FP"
	// JPKV7CodeWSTOEE – intra-EU distance sales of electronic services.
	JPKV7CodeWSTOEE JPKV7Code = "WSTO_EE"
	// JPKV7CodeIED – imported electronic services.
	JPKV7CodeIED JPKV7Code = "IED"
)
