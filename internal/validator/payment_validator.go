package validator

import (
	"embed"
	"encoding/json"
	"fmt"
	"go-payment-bridge/internal/model"
	"strings"

	"github.com/xeipuuv/gojsonschema"
)

const schemaPath = "schema/request_schema.json"

//go:embed schema/request_schema.json
var schemaFS embed.FS

// Reads and compiles schema once, then for each request it validates it
// and if invalid, returns detailed error messages
type PaymentValidator struct {
	schema *gojsonschema.Schema
}

func NewPaymentValidator() (*PaymentValidator, error) {
	schemaBytes, err := schemaFS.ReadFile(schemaPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read schema: %w", err)
	}

	schema, err := gojsonschema.NewSchema(gojsonschema.NewBytesLoader(schemaBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to compile schema: %w", err)
	}

	return &PaymentValidator{schema: schema}, nil
}

func (validator *PaymentValidator) Validate(req *model.PaymentRequest) error {
	reqJSON, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	result, err := validator.schema.Validate(gojsonschema.NewBytesLoader(reqJSON))
	if err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

	if !result.Valid() {
		return fmt.Errorf("validation failed: %s", formatValidationErrors(result))
	}

	return nil
}

func formatValidationErrors(result *gojsonschema.Result) string {
	var errors []string
	for _, err := range result.Errors() {
		errors = append(errors, err.String())
	}
	return strings.Join(errors, "; ")
}
