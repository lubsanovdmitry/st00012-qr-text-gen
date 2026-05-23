package sbpgen

import (
	"fmt"
	"reflect"
)

func GenerateST(details BankDetails) (string, error) {
	err := ValidateBankDetails(details)
	if err != nil {
		return "", err
	}
	result := "ST00012"
	// obligatory section
	typeRequiredFields := reflect.TypeOf(details.required)
	valueRequiredFields := reflect.ValueOf(details.required)
	numRequiredDetailsFields := valueRequiredFields.NumField()
	for i := range numRequiredDetailsFields {
		fieldValue := valueRequiredFields.Field(i)
		fieldType := typeRequiredFields.Field(i)
		result += fmt.Sprintf("|%s=%v", fieldType.Name, fieldValue)
	}
	// optional
	typeOptionalFields := reflect.TypeOf(details.optional)
	valueOptionalFields := reflect.ValueOf(details.optional)
	numOptionalFields := valueOptionalFields.NumField()
	for i := range numOptionalFields {
		fieldValue := valueOptionalFields.Field(i)
		fieldType := typeOptionalFields.Field(i)
		if fieldValue.Kind() == reflect.Ptr {
			if !fieldValue.IsNil() {
				result += fmt.Sprintf("|%s=%v", fieldType.Name, fieldValue.Elem())
			}
		} else {
			if !fieldValue.IsZero() {
				result += fmt.Sprintf("|%s=%v", fieldType.Name, fieldValue)
			}
		}
	}
	return result, nil
}
