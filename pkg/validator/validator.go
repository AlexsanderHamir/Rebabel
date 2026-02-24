package validator

import (
	"fmt"
	"reflect"
)

// Validate validates a value against a schema and returns an error if invalid
// inputPath and schemaPath are JSONPath-like strings for error reporting
func Validate(value interface{}, schema map[string]interface{}, inputPath string, schemaPath string) error {
	// Check for unsupported keywords first
	if err := checkUnsupportedKeywords(schema, schemaPath); err != nil {
		return err
	}

	// Get the type from schema
	schemaType, ok := schema["type"].(string)
	if !ok {
		return fmt.Errorf("schema %s: missing required field 'type'", schemaPath)
	}

	// Validate based on type
	switch schemaType {
	case "object":
		return validateObject(value, schema, inputPath, schemaPath)
	case "array":
		return validateArray(value, schema, inputPath, schemaPath)
	case "string":
		return validateString(value, schema, inputPath, schemaPath)
	case "number", "integer":
		return validateNumber(value, schema, inputPath, schemaPath)
	case "boolean":
		return validateBoolean(value, schema, inputPath, schemaPath)
	default:
		return fmt.Errorf("schema %s: unsupported type '%s'", schemaPath, schemaType)
	}
}

// checkUnsupportedKeywords checks for unsupported schema keywords
// Only keywords in the supported set are allowed; anything else is rejected
func checkUnsupportedKeywords(schema map[string]interface{}, schemaPath string) error {
	// Whitelist of supported keywords
	supported := map[string]bool{
		"type":                 true, // Required for all schemas
		"properties":           true, // Object keyword
		"required":             true, // Object keyword
		"additionalProperties": true, // Object keyword
		"items":                true, // Array keyword
		"enum":                 true, // Primitive constraint (all types)
		"minimum":              true, // Number/integer constraint
		"maximum":              true, // Number/integer constraint
		"minLength":            true, // String constraint
		"maxLength":            true, // String constraint
	}

	// Check all keys in schema against supported list
	for keyword := range schema {
		if !supported[keyword] {
			return fmt.Errorf("schema %s: unsupported keyword '%s'", schemaPath, keyword)
		}
	}

	// Recursively check nested schemas
	if properties, ok := schema["properties"].(map[string]interface{}); ok {
		for propName, propSchema := range properties {
			if propSchemaMap, ok := propSchema.(map[string]interface{}); ok {
				propPath := fmt.Sprintf("%s.properties.%s", schemaPath, propName)
				if err := checkUnsupportedKeywords(propSchemaMap, propPath); err != nil {
					return err
				}
			}
		}
	}

	if items, ok := schema["items"].(map[string]interface{}); ok {
		itemsPath := fmt.Sprintf("%s.items", schemaPath)
		if err := checkUnsupportedKeywords(items, itemsPath); err != nil {
			return err
		}
	}

	return nil
}

// validateObject validates an object value
func validateObject(value interface{}, schema map[string]interface{}, inputPath string, schemaPath string) error {
	valueMap, ok := value.(map[string]interface{})
	if !ok {
		return fmt.Errorf("input %s: expected object, got %s", inputPath, getTypeName(value))
	}

	// Check required properties
	if required, ok := schema["required"].([]interface{}); ok {
		for _, req := range required {
			reqName, ok := req.(string)
			if !ok {
				continue
			}
			if _, exists := valueMap[reqName]; !exists {
				return fmt.Errorf("input %s: missing required property '%s'", inputPath, reqName)
			}
		}
	}

	// Validate properties
	if properties, ok := schema["properties"].(map[string]interface{}); ok {
		for propName, propSchema := range properties {
			propValue, exists := valueMap[propName]
			if !exists {
				continue // Optional properties are allowed to be missing
			}

			propSchemaMap, ok := propSchema.(map[string]interface{})
			if !ok {
				continue
			}

			propInputPath := fmt.Sprintf("%s.%s", inputPath, propName)
			propSchemaPath := fmt.Sprintf("%s.properties.%s", schemaPath, propName)
			if err := Validate(propValue, propSchemaMap, propInputPath, propSchemaPath); err != nil {
				return err
			}
		}
	}

	// Check additionalProperties
	if additionalProps, ok := schema["additionalProperties"].(bool); ok && !additionalProps {
		// Collect all property names from schema
		allowedProps := make(map[string]bool)
		if properties, ok := schema["properties"].(map[string]interface{}); ok {
			for propName := range properties {
				allowedProps[propName] = true
			}
		}

		// Check for unknown properties
		for propName := range valueMap {
			if !allowedProps[propName] {
				return fmt.Errorf("input %s.%s: additional property not allowed", inputPath, propName)
			}
		}
	}

	return nil
}

// validateArray validates an array value
func validateArray(value interface{}, schema map[string]interface{}, inputPath string, schemaPath string) error {
	valueSlice, ok := value.([]interface{})
	if !ok {
		return fmt.Errorf("input %s: expected array, got %s", inputPath, getTypeName(value))
	}

	// Validate items if schema has items
	if items, ok := schema["items"].(map[string]interface{}); ok {
		itemsPath := fmt.Sprintf("%s.items", schemaPath)
		for i, itemValue := range valueSlice {
			itemInputPath := fmt.Sprintf("%s[%d]", inputPath, i)
			if err := Validate(itemValue, items, itemInputPath, itemsPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// validateString validates a string value
func validateString(value interface{}, schema map[string]interface{}, inputPath string, schemaPath string) error {
	strValue, ok := value.(string)
	if !ok {
		return fmt.Errorf("input %s: expected string, got %s", inputPath, getTypeName(value))
	}

	// Check enum
	if enum, ok := schema["enum"].([]interface{}); ok {
		found := false
		for _, enumValue := range enum {
			if enumStr, ok := enumValue.(string); ok && enumStr == strValue {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("input %s: value '%s' not in enum", inputPath, strValue)
		}
	}

	// Check minLength
	if minLength, ok := getInt(schema["minLength"]); ok {
		if len(strValue) < minLength {
			return fmt.Errorf("input %s: string length %d is less than minimum %d", inputPath, len(strValue), minLength)
		}
	}

	// Check maxLength
	if maxLength, ok := getInt(schema["maxLength"]); ok {
		if len(strValue) > maxLength {
			return fmt.Errorf("input %s: string length %d exceeds maximum %d", inputPath, len(strValue), maxLength)
		}
	}

	return nil
}

// validateNumber validates a number or integer value
func validateNumber(value interface{}, schema map[string]interface{}, inputPath string, schemaPath string) error {
	var numValue float64
	var isInt bool

	switch v := value.(type) {
	case float64:
		numValue = v
		isInt = false
	case int:
		numValue = float64(v)
		isInt = true
	case int64:
		numValue = float64(v)
		isInt = true
	default:
		return fmt.Errorf("input %s: expected number, got %s", inputPath, getTypeName(value))
	}

	// For integer type, check if it's actually an integer
	if schema["type"] == "integer" && !isInt && numValue != float64(int64(numValue)) {
		return fmt.Errorf("input %s: expected integer, got number", inputPath)
	}

	// Check enum
	if enum, ok := schema["enum"].([]interface{}); ok {
		found := false
		for _, enumValue := range enum {
			var enumNum float64
			switch ev := enumValue.(type) {
			case float64:
				enumNum = ev
			case int:
				enumNum = float64(ev)
			case int64:
				enumNum = float64(ev)
			default:
				continue
			}
			if enumNum == numValue {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("input %s: value %g not in enum", inputPath, numValue)
		}
	}

	// Check minimum
	if minimum, ok := getNumber(schema["minimum"]); ok {
		if numValue < minimum {
			return fmt.Errorf("input %s: value %g is less than minimum %g", inputPath, numValue, minimum)
		}
	}

	// Check maximum
	if maximum, ok := getNumber(schema["maximum"]); ok {
		if numValue > maximum {
			return fmt.Errorf("input %s: value %g exceeds maximum %g", inputPath, numValue, maximum)
		}
	}

	return nil
}

// validateBoolean validates a boolean value
func validateBoolean(value interface{}, schema map[string]interface{}, inputPath string, schemaPath string) error {
	_, ok := value.(bool)
	if !ok {
		return fmt.Errorf("input %s: expected boolean, got %s", inputPath, getTypeName(value))
	}

	// Check enum
	if enum, ok := schema["enum"].([]interface{}); ok {
		found := false
		for _, enumValue := range enum {
			if enumBool, ok := enumValue.(bool); ok && enumBool == value {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("input %s: value %v not in enum", inputPath, value)
		}
	}

	return nil
}

// getTypeName returns a string representation of the value's type
func getTypeName(value interface{}) string {
	if value == nil {
		return "null"
	}
	return reflect.TypeOf(value).Kind().String()
}

// getNumber extracts a float64 from various numeric types
func getNumber(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case int32:
		return float64(v), true
	case int16:
		return float64(v), true
	case int8:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint64:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint8:
		return float64(v), true
	default:
		return 0, false
	}
}

// getInt extracts an int from various integer types
func getInt(value interface{}) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case int32:
		return int(v), true
	case int16:
		return int(v), true
	case int8:
		return int(v), true
	case uint:
		return int(v), true
	case uint64:
		return int(v), true
	case uint32:
		return int(v), true
	case uint16:
		return int(v), true
	case uint8:
		return int(v), true
	default:
		return 0, false
	}
}
