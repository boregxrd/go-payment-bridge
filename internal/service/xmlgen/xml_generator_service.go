package xmlgen

import (
	"encoding/xml"
	"fmt"
	"mambu-payments/internal/model"
	"os"
	"path/filepath"
	"time"
)

// PaymentXMLGenerator generates XML files for bank payments
// Following Single Responsibility - only XML generation
type PaymentXMLGenerator struct {
	bankFolder string
}

// NewPaymentXMLGenerator creates a new XML generator
func NewPaymentXMLGenerator(bankFolder string) *PaymentXMLGenerator {
	return &PaymentXMLGenerator{
		bankFolder: bankFolder,
	}
}

// Document represents the XML structure matching pain.008.002.02 schema
type Document struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:pain.008.002.02 Document"`
	GrpHdr  GrpHdr   `xml:"GrpHdr"`
	Cdtr    Cdtr     `xml:"Cdtr"`
	Dbtr    Dbtr     `xml:"Dbtr"`
	Amt     Amt      `xml:"Amt"`
}

type GrpHdr struct {
	MsgId   string    `xml:"MsgId"`
	CreDtTm time.Time `xml:"CreDtTm"`
}

type Cdtr struct {
	Nm       string   `xml:"Nm"`
	CdtrAcct CdtrAcct `xml:"CdtrAcct"`
}

type Dbtr struct {
	Nm       string   `xml:"Nm"`
	CdtrAcct CdtrAcct `xml:"CdtrAcct"`
}

type CdtrAcct struct {
	Id Id `xml:"Id"`
}

type Id struct {
	IBAN string `xml:"IBAN"`
}

type Amt struct {
	Ccy   string  `xml:"Ccy,attr"`
	Value float64 `xml:",chardata"`
}

// GeneratePaymentXML creates an XML file for the payment
// Following Open/Closed Principle - can extend without modifying
func (g *PaymentXMLGenerator) GeneratePaymentXML(payment *model.Payment) error {
	// Ensure bank folder exists
	if err := os.MkdirAll(g.bankFolder, 0755); err != nil {
		return fmt.Errorf("failed to create bank folder: %w", err)
	}

	// Create XML document structure
	doc := Document{
		GrpHdr: GrpHdr{
			MsgId:   payment.IdempotencyUniqueKey,
			CreDtTm: time.Now().UTC(),
		},
		Cdtr: Cdtr{
			Nm: payment.CreditorName,
			CdtrAcct: CdtrAcct{
				Id: Id{
					IBAN: payment.CreditorIBAN,
				},
			},
		},
		Dbtr: Dbtr{
			Nm: payment.DebtorName,
			CdtrAcct: CdtrAcct{
				Id: Id{
					IBAN: payment.DebtorIBAN,
				},
			},
		},
		Amt: Amt{
			Ccy:   "EUR",
			Value: payment.Amount,
		},
	}

	// Marshal to XML
	xmlData, err := xml.MarshalIndent(doc, "", "    ")
	if err != nil {
		return fmt.Errorf("failed to marshal XML: %w", err)
	}

	// Add XML declaration
	xmlWithHeader := []byte(xml.Header + string(xmlData))

	// Write to file
	filename := fmt.Sprintf("payment_%s.xml", payment.IdempotencyUniqueKey)
	filePath := filepath.Join(g.bankFolder, filename)

	if err := os.WriteFile(filePath, xmlWithHeader, 0644); err != nil {
		return fmt.Errorf("failed to write XML file: %w", err)
	}

	return nil
}
