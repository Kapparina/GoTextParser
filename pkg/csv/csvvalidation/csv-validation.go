package csvvalidation

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/dimchansky/utfbom"
	"github.com/gocarina/gocsv"
)

func ValidateNoNewLines[T any](data io.Reader) error {
	validFunc := func(r T) error {
		val := reflect.ValueOf(r)
		typ := val.Type()
		if val.Kind() != reflect.Struct {
			return errors.New("Expected struct, got " + typ.Kind().String())
		}
		for i := 0; i < val.NumField(); i++ {
			field := val.Field(i)
			fieldName := typ.Field(i).Name
			if field.Kind() == reflect.String {
				str := field.String()
				if strings.Contains(str, "\n") || strings.Contains(str, "\r") {
					return fmt.Errorf("invalid character in field %s: %s", fieldName, str)
				}
			}
		}
		return nil
	}
	if err := gocsv.UnmarshalToCallbackWithError(utfbom.SkipOnly(data), validFunc); err != nil {
		return err
	}
	return nil
}
