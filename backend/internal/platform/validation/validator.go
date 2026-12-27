// Package validation provides the backend's shared request-validation layer.
package validation

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/platform/apperr"
)

const maxPageOffset = 1_000_000

// Page contains validated pagination parameters.
type Page struct {
	Limit  int32
	Offset int32
}

// Validator validates request bodies, path parameters, and query parameters.
type Validator struct {
	validate *validator.Validate
}

// New creates a request validator.
func New() *Validator {
	return &Validator{validate: validator.New()}
}

// BindAndValidate binds a JSON request body and validates the resulting DTO.
func (v *Validator) BindAndValidate(c fiber.Ctx, dst any) error {
	if !hasJSONContentType(c) {
		return invalidRequest(map[string][]string{
			"body": {"must use the application/json content type"},
		})
	}
	if err := c.Bind().Body(dst); err != nil {
		return invalidRequest(map[string][]string{
			"body": {"must be a valid request body"},
		})
	}
	return v.ValidateStruct(dst)
}

// BindAndValidateQuery binds query parameters to a struct and validates it.
// Uses Fiber's query binder which maps query string keys to struct fields.
func (v *Validator) BindAndValidateQuery(c fiber.Ctx, dst any) error {
	if err := c.Bind().Query(dst); err != nil {
		return invalidRequest(map[string][]string{
			"query": {"must be valid query parameters"},
		})
	}
	return v.ValidateStruct(dst)
}

// BindAndValidateList binds a JSON array body, validates its item count, and
// validates every item in the array.
func (v *Validator) BindAndValidateList(c fiber.Ctx, dst any, minItems, maxItems int) error {
	if !hasJSONContentType(c) {
		return invalidRequest(map[string][]string{
			"body": {"must use the application/json content type"},
		})
	}
	if err := c.Bind().Body(dst); err != nil {
		return invalidRequest(map[string][]string{
			"body": {"must be a valid request body"},
		})
	}

	value := reflect.ValueOf(dst)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return apperr.New(apperr.INTERNAL_ERROR, "invalid list validation configuration")
	}
	value = value.Elem()
	if value.Kind() != reflect.Slice && value.Kind() != reflect.Array {
		return apperr.New(apperr.INTERNAL_ERROR, "invalid list validation configuration")
	}

	length := value.Len()
	if length < minItems {
		return invalidRequest(map[string][]string{
			"body": {fmt.Sprintf("must contain at least %d items", minItems)},
		})
	}
	if length > maxItems {
		return invalidRequest(map[string][]string{
			"body": {fmt.Sprintf("must contain at most %d items", maxItems)},
		})
	}

	for i := 0; i < length; i++ {
		if err := v.ValidateStruct(value.Index(i).Interface()); err != nil {
			return err
		}
	}
	return nil
}

// ValidateStruct validates a DTO's validate tags and returns field-level
// errors in the canonical request-error shape.
func (v *Validator) ValidateStruct(value any) error {
	if value == nil {
		return apperr.New(apperr.INTERNAL_ERROR, "invalid validation configuration")
	}

	err := v.validate.Struct(value)
	if err == nil {
		return nil
	}

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return apperr.New(apperr.INTERNAL_ERROR, "invalid request validation configuration")
	}

	fieldErrors := make(map[string][]string)
	for _, fieldError := range validationErrors {
		field := fieldName(fieldError)
		message := validationMessage(fieldError)
		fieldErrors[field] = append(fieldErrors[field], message)
	}

	return invalidRequest(fieldErrors)
}

// UUIDParam parses and validates a UUID path parameter.
func (v *Validator) UUIDParam(c fiber.Ctx, name string) (uuid.UUID, error) {
	value := c.Params(name)
	if value == "" {
		return uuid.Nil, invalidRequest(map[string][]string{
			name: {"is required"},
		})
	}

	parsed, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, invalidRequest(map[string][]string{
			name: {"must be a valid UUID"},
		})
	}
	return parsed, nil
}

// Pagination parses and validates limit and offset query parameters. Missing
// values use the configured default; a limit above the configured maximum is
// rejected rather than silently truncated.
func (v *Validator) Pagination(c fiber.Ctx, defaultLimit, maxLimit int) (Page, error) {
	if defaultLimit < 1 || maxLimit < defaultLimit {
		return Page{}, apperr.New(apperr.INTERNAL_ERROR, "invalid pagination configuration")
	}

	limit := defaultLimit
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || parsed < 1 || parsed > int64(maxLimit) {
			return Page{}, invalidRequest(map[string][]string{
				"limit": {fmt.Sprintf("must be an integer between 1 and %d", maxLimit)},
			})
		}
		limit = int(parsed)
	}

	offset := 0
	if raw := c.Query("offset"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || parsed < 0 || parsed > maxPageOffset {
			return Page{}, invalidRequest(map[string][]string{
				"offset": {fmt.Sprintf("must be an integer between 0 and %d", maxPageOffset)},
			})
		}
		offset = int(parsed)
	}

	return Page{Limit: int32(limit), Offset: int32(offset)}, nil
}

// DateRange validates that an inclusive date range is not reversed.
func DateRange(start, end time.Time) error {
	if end.Before(start) {
		return invalidRequest(map[string][]string{
			"end_date": {"must be on or after start_date"},
		})
	}
	return nil
}

func hasJSONContentType(c fiber.Ctx) bool {
	contentType := strings.ToLower(c.Get(fiber.HeaderContentType))
	return strings.HasPrefix(contentType, fiber.MIMEApplicationJSON)
}

func invalidRequest(fieldErrors map[string][]string) error {
	return apperr.New(apperr.INVALID_REQUEST, "request validation failed").WithErrors(fieldErrors)
}

func fieldName(fieldError validator.FieldError) string {
	namespace := fieldError.Namespace()
	parts := strings.Split(namespace, ".")
	if len(parts) <= 1 {
		return snakeCase(fieldError.Field())
	}

	converted := make([]string, 0, len(parts)-1)
	for _, part := range parts[1:] {
		converted = append(converted, snakeCase(part))
	}
	return strings.Join(converted, ".")
}

func validationMessage(fieldError validator.FieldError) string {
	param := fieldError.Param()
	switch fieldError.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "uuid":
		return "must be a valid UUID"
	case "len":
		return fmt.Sprintf("must be exactly %s characters", param)
	case "min":
		return fmt.Sprintf("must be at least %s", param)
	case "max":
		return fmt.Sprintf("must be at most %s", param)
	case "oneof":
		return fmt.Sprintf("must be one of: %s", strings.ReplaceAll(param, " ", ", "))
	case "numeric":
		return "must contain only digits"
	case "number":
		return "must be a valid number"
	case "datetime":
		return "must be a valid date in YYYY-MM-DD format"
	case "gt":
		return fmt.Sprintf("must be greater than %s", param)
	case "gte":
		return fmt.Sprintf("must be greater than or equal to %s", param)
	case "lt":
		return fmt.Sprintf("must be less than %s", param)
	case "lte":
		return fmt.Sprintf("must be less than or equal to %s", param)
	default:
		return "failed validation"
	}
}

func snakeCase(value string) string {
	var result strings.Builder
	result.Grow(len(value) + 4)
	runes := []rune(value)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			previousIsLower := i > 0 && unicode.IsLower(runes[i-1])
			startsAcronymWord := i > 0 && i+1 < len(runes) && unicode.IsUpper(runes[i-1]) && unicode.IsLower(runes[i+1])
			if previousIsLower || startsAcronymWord {
				result.WriteByte('_')
			}
			result.WriteRune(unicode.ToLower(r))
			continue
		}
		result.WriteRune(r)
	}
	return result.String()
}

// NullableString converts a sql.NullString to a plain string, returning
// an empty string if the value is not set. Useful for converting database
// NULL values to empty strings in API responses.
func NullableString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}
