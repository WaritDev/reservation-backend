package httpresponse

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// ResponseEncoder validates conventions: Satang as integer, Times as RFC 3339 with offset
type ResponseEncoder struct{}

// NewResponseEncoder creates a new ResponseEncoder
func NewResponseEncoder() *ResponseEncoder {
	return &ResponseEncoder{}
}

// Encode validates conventions and encodes data to JSON bytes
func (e *ResponseEncoder) Encode(v any) ([]byte, error) {
	if err := e.Validate(v); err != nil {
		return nil, err
	}
	return json.Marshal(v)
}

// Validate checks for forbidden floats (e.g. money fields) and invalid timestamps
func (e *ResponseEncoder) Validate(v any) error {
	if v == nil {
		return nil
	}
	val := reflect.ValueOf(v)
	return e.validateValue(val, "")
}

func (e *ResponseEncoder) validateValue(val reflect.Value, path string) error {
	for val.Kind() == reflect.Pointer || val.Kind() == reflect.Interface {
		if val.IsNil() {
			return nil
		}
		val = val.Elem()
	}

	switch val.Kind() {
	case reflect.Float32, reflect.Float64:
		fieldName := path
		if fieldName == "" {
			fieldName = "value"
		}
		return fmt.Errorf("field %s holds float value (%v): monetary and numeric amounts must be integer Satang", fieldName, val.Interface())

	case reflect.Struct:
		if t, ok := val.Interface().(time.Time); ok {
			formatted := t.Format(time.RFC3339)
			if !hasExplicitOffset(formatted) {
				return fmt.Errorf("field %s timestamp '%s' lacks timezone offset", path, formatted)
			}
			return nil
		}

		t := val.Type()
		for i := 0; i < val.NumField(); i++ {
			field := t.Field(i)
			if !field.IsExported() {
				continue
			}
			fieldName := field.Name
			tag := field.Tag.Get("json")
			if tag != "" {
				parts := strings.Split(tag, ",")
				if parts[0] == "-" {
					continue
				}
				if parts[0] != "" {
					fieldName = parts[0]
				}
			}

			subPath := fieldName
			if path != "" {
				subPath = path + "." + fieldName
			}
			if err := e.validateValue(val.Field(i), subPath); err != nil {
				return err
			}
		}

	case reflect.Map:
		for _, key := range val.MapKeys() {
			subPath := fmt.Sprintf("%v", key.Interface())
			if path != "" {
				subPath = path + "." + subPath
			}
			mapVal := val.MapIndex(key)
			if err := e.validateValue(mapVal, subPath); err != nil {
				return err
			}
		}

	case reflect.Slice, reflect.Array:
		for i := 0; i < val.Len(); i++ {
			subPath := fmt.Sprintf("%s[%d]", path, i)
			if err := e.validateValue(val.Index(i), subPath); err != nil {
				return err
			}
		}

	case reflect.String:
		str := val.String()
		if isTimestampFormat(str) && !hasExplicitOffset(str) {
			return fmt.Errorf("field %s timestamp '%s' lacks timezone offset", path, str)
		}
	}

	return nil
}

func hasExplicitOffset(s string) bool {
	if strings.HasSuffix(s, "Z") {
		return true
	}
	if len(s) >= 6 {
		tail := s[len(s)-6:]
		if (tail[0] == '+' || tail[0] == '-') && tail[3] == ':' {
			return true
		}
	}
	return false
}

func isTimestampFormat(s string) bool {
	if len(s) >= 19 && s[4] == '-' && s[7] == '-' && (s[10] == 'T' || s[10] == ' ') {
		return true
	}
	return false
}
