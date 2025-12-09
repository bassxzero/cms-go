package validators

import (
	"log"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales"
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type LaravelError struct {
	Message string              `json:"message"`
	Errors  map[string][]string `json:"errors"`
}

var enLocale locales.Translator
var uni *ut.UniversalTranslator
var trans ut.Translator

var errorMessageMap = map[string]string{
	"required": "The {0} field is required.",
	"max":      "The {0} field must not be greater than {1} characters.",
}

func Initialize() {
	enLocale = en.New()
	uni = ut.New(enLocale, enLocale)
	trans, _ = uni.GetTranslator("en")

	if validate, ok := binding.Validator.Engine().(*validator.Validate); ok {

		for key, message := range errorMessageMap {
			err := validate.RegisterTranslation(key, trans,
				func(ut ut.Translator) error {
					return ut.Add(key, message, true)
				},
				func(ut ut.Translator, fe validator.FieldError) string {
					// This function supplies the placeholders for the each error message.

					// If neither is set, it falls back to the raw key with underscores and dots turned into spaces, then uppercases the first letter (e.g., url_slug → “Url slug”, items.0.name → “Items 0 name”).
					// That’s the normalization Laravel does before injecting {attribute} into validation messages.

					display := strings.ReplaceAll(fe.Field(), "_", " ")

					t, _ := ut.T(fe.ActualTag(), display, fe.Param())
					return t
				},
			)

			if err != nil {
				log.Println("Error registering translation:", err)
			}
		}

		validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]

			// If they don't have a json tag annotation, use the normal field
			if name == "-" || name == "" {
				return fld.Name
			}

			return name
		})

	}
}

func NewLaravelError() *LaravelError {
	var out LaravelError
	out.Errors = make(map[string][]string)

	return &out
}

func getJSONFieldName(obj any, field string) string {
	t := reflect.TypeOf(obj)

	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if sf, ok := t.FieldByName(field); ok {
		tag := sf.Tag.Get("json")
		if tag != "" {
			return tag
		}
	}

	return field // fallback to struct field name
}

func ConvertErrorsToLaravelErrorFormat(errs validator.ValidationErrors, obj any) *LaravelError {
	out := *NewLaravelError()

	// Iterate through all validation errors
	for _, fe := range errs {

		if out.Message == "" {
			// Set the top message
			out.Message = fe.Translate(trans)
		}

		prettyFieldName := getJSONFieldName(obj, fe.Field())

		errorArray := []string{}
		errorArray = append(errorArray, fe.Translate(trans))

		out.Errors[prettyFieldName] = errorArray
	}

	return &out
}
