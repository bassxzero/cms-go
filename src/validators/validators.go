package validators

import (
	"cms/types"
	"fmt"
	"log"
	"reflect"
	"regexp"
	"strings"
	"time"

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
	"slug":     "The {0} field must only contain letters, numbers, dashes, forward slashes, underscores, and may not contain a trailing slash.",
	"iso8601":  "The {0} must be a valid ISO8601 date.",
}

func Initialize() {
	addValidators()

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

func GetJSONFieldName(obj any, field string) string {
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

		prettyFieldName := GetJSONFieldName(obj, fe.Field())

		errorArray := []string{}
		errorArray = append(errorArray, fe.Translate(trans))

		out.Errors[prettyFieldName] = errorArray
	}

	return &out
}

// Custom validators section

func addValidators() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("slug", slugValidator)
		v.RegisterValidation("iso8601", iso8601Validator)
	}
}

// ParseISO8601 attempts to parse an ISO 8601 string using multiple common layouts.
func ParseISO8601(dateString string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano, // This covers "2022-02-02T01:02:03.422Z", "2023-12-22T23:12:01.000+09:00", etc.
		time.RFC3339,     // This covers "2023-12-22T23:12:01+09:00", "2023-11-10T02:20:00Z", etc.
		// Common layout with Z and no fractionals: 2006-01-02T15:04:05Z
		"2006-01-02T15:04:05Z",
		// Common layout with offset and no fractionals: 2006-01-02T15:04:05-07:00
		"2006-01-02T15:04:05-07:00",
		// Common layout with fractional seconds and Z: 2006-01-02T15:04:05.999Z
		"2006-01-02T15:04:05.999Z",
		// Common layout with fractional seconds and offset: 2006-01-02T15:04:05.999-07:00
		"2006-01-02T15:04:05.999-07:00",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, dateString); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("could not parse date string '%s' with any known ISO 8601 layout", dateString)
}

// // ParseISO8601 attempts to parse an ISO 8601 string using multiple common layouts.
// func ParseToJSTTime(dateString string) (types.JSTTime, error) {
// 	if t, err := ParseISO8601(dateString); err == nil {
// 		return types.NewJSTTime(t), nil
// 	}

// 	return types.JSTTime{}, fmt.Errorf("could not parse date string '%s' with any known ISO 8601 layout", dateString)
// }

var iso8601Validator validator.Func = func(fl validator.FieldLevel) bool {

	var stringValue string

	switch v := fl.Field().Interface().(type) {
	case string:
		stringValue = v
		// fmt.Print(v, " This this is a string\n")
	case types.JSTTime:
		stringValue = v.String()
		// fmt.Print(v, " This this is a JST thing\n")
	default:
		// fmt.Print(fl, " is not a string or JST time\n")
		return false
	}

	// stringValue is always a string her
	// fmt.Print(stringValue, " We are in the lower\n")

	_, err := ParseISO8601(stringValue)

	// fmt.Print(err, " this is our error thing\n")

	return err == nil

	// Simple test
	// dates := []string{
	// 	// We want to allow the following formats:
	// 	"2023-11-10T02:20:00Z",
	// 	"2022-02-02T01:02:03+00:00",
	// 	"2022-02-02T01:02:03-00:00",
	// 	"2022-02-02T01:02:03.422Z",
	// 	"2022-02-02T01:02:03.422+00:00",
	// 	"2022-02-02T01:02:03.422-00:00",

	// 	// Don"t allow
	// 	"2023-11-10T",                      // time missing
	// 	"2023-11-10T02:20:00",              // zone info missing
	// 	"2023-11-10T02:20:00+0000",         // missing :. It's fine, but I think carbon can't parse it?
	// 	"2023-11-10T02:20:00.233333+00:00", // too many digits in the milliseconds

	// 	"2023-14-10T14:20:00Z",      // wrong month
	// 	"2023-02-10T25:20:00Z",      // wrong time
	// 	"2021-02-29T02:20:00Z",      // invalid leap year
	// 	"2023-02-10T01:20:00-30:00", // wrong time zone hours
	// 	"2023-02-10T01:20:00-9:20",  // wrong time zone mins
	// }

	// for _, dt := range dates {
	// 	_, err := ParseISO8601(dt)
	// 	fmt.Printf("'%s' is a valid date: %t\n", dt, err == nil)
	// }
}

var slugValidator validator.Func = func(fl validator.FieldLevel) bool {

	stringValue, ok := fl.Field().Interface().(string)

	if !ok {
		// failed string assertion
		return false
	}

	regex := regexp.MustCompile(`^[a-zA-Z0-9_\-/]*[a-zA-Z0-9_-]$`)
	match := regex.FindStringSubmatch(stringValue)

	if len(match) != 1 {
		return false
	}

	return true
}
