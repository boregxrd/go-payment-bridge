package validator

import (
	"embed"
	"encoding/json"
	"fmt"
	"mambu-payments/internal/model"

	"github.com/xeipuuv/gojsonschema"
)

//go:embed schema/request_schema.json
var schemaFS embed.FS

// paymentValidator implements PaymentValidator interface
type paymentValidator struct {
	schema *gojsonschema.Schema
}

// NewPaymentValidator creates a new payment validator
// Following Dependency Inversion - returns interface, not concrete type
func NewPaymentValidator() (*paymentValidator, error) {
	// Load schema from embedded file
	schemaBytes, err := schemaFS.ReadFile("schema/request_schema.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read schema file: %w", err)
	}

	// Compile the JSON schema
	schemaLoader := gojsonschema.NewBytesLoader(schemaBytes)
	schema, err := gojsonschema.NewSchema(schemaLoader)
	if err != nil {
		return nil, fmt.Errorf("failed to compile schema: %w", err)
	}

	return &paymentValidator{
		schema: schema,
	}, nil
}

// Validate validates a payment request against the JSON schema
// Following Single Responsibility - only validation logic
func (v *paymentValidator) Validate(req *model.PaymentRequest) error {
	// Convert request to JSON for validation
	reqJSON, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	// Validate against schema
	documentLoader := gojsonschema.NewBytesLoader(reqJSON)
	result, err := v.schema.Validate(documentLoader)
	if err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

	if !result.Valid() {
		// Collect all validation errors
		var errMsg string
		for i, desc := range result.Errors() {
			if i > 0 {
				errMsg += "; "
			}
			errMsg += desc.String()
		}
		return fmt.Errorf("validation failed: %s", errMsg)
	}

	return nil
}
