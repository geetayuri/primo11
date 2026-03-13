package validation

import (
	"log"
	"reflect"
	"sync"

	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/th"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	enTranslations "github.com/go-playground/validator/v10/translations/en"
	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Constants for validation
const (
	OBJECT_ID = "objectid"
)

// Constants for validation
const (
	LANGUAGE_EN = "en"
	LANGUAGE_TH = "th"
)

// VALIDATOR is the singleton instance of the validator
var (
	VALIDATOR           *validator.Validate
	once                sync.Once
	universalTranslator *ut.UniversalTranslator
	translator          ut.Translator
)

type StructValidator struct {
	validator *validator.Validate
}

// NewStructValidator
func NewStructValidator() fiber.StructValidator {
	return &StructValidator{
		GetValidator(),
	}
}

// Validate implements the fiber.StructValidator interface
func (sv *StructValidator) Validate(s interface{}) error {
	return sv.validator.Struct(s)
}

// GetValidator returns the singleton validator instance
func GetValidator() *validator.Validate {
	once.Do(func() {
		VALIDATOR = validator.New()

		// Register validation
		VALIDATOR.RegisterCustomTypeFunc(ValidateValuer, primitive.ObjectID{})
		if err := VALIDATOR.RegisterValidation(OBJECT_ID, ValidateObjectID); err != nil {
			log.Printf("Error registering validation: %v", err)
		}

		// Register tag name function to use json tag names in errors
		VALIDATOR.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := fld.Tag.Get("json")
			if name == "" {
				return fld.Name
			}
			return name
		})

		// Initialize translator
		en := en.New()
		th := th.New()
		universalTranslator = ut.New(en, en, th)

		// Set default translator to English
		translator, _ = universalTranslator.GetTranslator(LANGUAGE_EN)

		// Register default translations
		if err := enTranslations.RegisterDefaultTranslations(VALIDATOR, translator); err != nil {
			log.Printf("Error registering default translations: %v", err)
		}

	})
	return VALIDATOR
}

// ValidateStruct validates a struct based on validation tags
// Returns error if validation fails
// Note: This version doesn't use context and uses the current translator setting
func ValidateStruct(s interface{}) error {
	return GetValidator().Struct(s)
}

// ValidateStructCtx validates a struct using fiber context
// Automatically sets language based on Accept-Language header
// Returns error if validation fails
func ValidateStructCtx(c fiber.Ctx, s interface{}) error {
	if c == nil {
		return ValidateStruct(s)
	}

	lang := c.Get(fiber.HeaderAcceptLanguage, LANGUAGE_EN)
	if lang == "" {
		lang = LANGUAGE_EN
	}

	return GetValidator().StructCtx(c.Context(), s)
}

// ValidateValuer implements validator.CustomTypeFunc for primitive.ObjectID
func ValidateValuer(field reflect.Value) interface{} {
	if valuer, ok := field.Interface().(primitive.ObjectID); ok {
		return valuer.Hex()
	}
	return nil
}

// ValidateObjectID validates if the field contains a valid MongoDB ObjectID
func ValidateObjectID(fl validator.FieldLevel) bool {
	field := fl.Field()

	switch field.Kind() {
	case reflect.String:
		// Check if string can be converted to a valid ObjectID
		s := field.String()
		if s == "" {
			return true // Empty strings are handled by the required tag
		}
		_, err := primitive.ObjectIDFromHex(s)
		return err == nil
	default:
		// For non-string fields, check if it's a valid ObjectID directly
		if oid, ok := field.Interface().(primitive.ObjectID); ok {
			return !oid.IsZero()
		}
		return false
	}
}
