package xmlgen

import (
	"encoding/xml"
	"fmt"
	"go-payment-bridge/internal/model"
	"os"
	"path/filepath"
	"time"
)

const (
	dirPerm  = 0755 // Directory permissions (rwxr-xr-x)
	filePerm = 0644 // File permissions (rw-r--r--)
)

// Generates XML files for bank payments
type PaymentXMLGenerator struct {
	bankFolder string
}

func NewPaymentXMLGenerator(bankFolder string) *PaymentXMLGenerator {
	return &PaymentXMLGenerator{
		bankFolder: bankFolder,
	}
}

func (g *PaymentXMLGenerator) GeneratePaymentXML(payment *model.Payment) error {
	if err := os.MkdirAll(g.bankFolder, dirPerm); err != nil {
		return fmt.Errorf("failed to create bank folder: %w", err)
	}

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

	filename := fmt.Sprintf("payment_%s.xml", payment.IdempotencyUniqueKey)
	filePath := filepath.Join(g.bankFolder, filename)

	if err := os.WriteFile(filePath, xmlWithHeader, filePerm); err != nil {
		return fmt.Errorf("failed to write XML file: %w", err)
	}

	return nil
}
