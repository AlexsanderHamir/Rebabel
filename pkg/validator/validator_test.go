package validator

import (
	"testing"
)

func TestValidate_MissingRequiredProperty(t *testing.T) {
	schema := map[string]interface{}{
		"type":     "object",
		"required": []interface{}{"values"},
		"properties": map[string]interface{}{
			"values": map[string]interface{}{
				"type": "array",
			},
		},
	}

	input := map[string]interface{}{
		"multiplier": 2,
	}

	err := Validate(input, schema, "$", "$")
	if err == nil {
		t.Error("Expected error for missing required property, got nil")
		return
	}

	expectedMsg := "input $: missing required property 'values'"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error '%s', got '%s'", expectedMsg, err.Error())
	}
}

func TestValidate_WrongType(t *testing.T) {
	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"values": map[string]interface{}{
				"type": "array",
				"items": map[string]interface{}{
					"type": "number",
				},
			},
		},
	}

	input := map[string]interface{}{
		"values": "not an array",
	}

	err := Validate(input, schema, "$", "$")
	if err == nil {
		t.Error("Expected error for wrong type, got nil")
		return
	}

	expectedMsg := "input $.values: expected array, got string"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error '%s', got '%s'", expectedMsg, err.Error())
	}
}

func TestValidate_AdditionalPropertiesFalse(t *testing.T) {
	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"values": map[string]interface{}{
				"type": "array",
			},
		},
		"additionalProperties": false,
	}

	input := map[string]interface{}{
		"values":  []interface{}{1, 2, 3},
		"unknown": "field",
	}

	err := Validate(input, schema, "$", "$")
	if err == nil {
		t.Error("Expected error for additional property, got nil")
		return
	}

	expectedMsg := "input $.unknown: additional property not allowed"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error '%s', got '%s'", expectedMsg, err.Error())
	}
}

func TestValidate_ArrayItems(t *testing.T) {
	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"values": map[string]interface{}{
				"type": "array",
				"items": map[string]interface{}{
					"type": "number",
				},
			},
		},
	}

	// Valid: all items are numbers
	input1 := map[string]interface{}{
		"values": []interface{}{1, 2, 3},
	}
	if err := Validate(input1, schema, "$", "$"); err != nil {
		t.Errorf("Expected valid input, got error: %v", err)
	}

	// Invalid: one item is a string
	input2 := map[string]interface{}{
		"values": []interface{}{1, "two", 3},
	}
	err := Validate(input2, schema, "$", "$")
	if err == nil {
		t.Error("Expected error for invalid array item, got nil")
		return
	}

	expectedMsg := "input $.values[1]: expected number, got string"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error '%s', got '%s'", expectedMsg, err.Error())
	}
}

func TestValidate_UnsupportedKeyword(t *testing.T) {
	schema := map[string]interface{}{
		"type":  "object",
		"oneOf": []interface{}{},
	}

	input := map[string]interface{}{}

	err := Validate(input, schema, "$", "$")
	if err == nil {
		t.Error("Expected error for unsupported keyword, got nil")
		return
	}

	expectedMsg := "schema $: unsupported keyword 'oneOf'"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error '%s', got '%s'", expectedMsg, err.Error())
	}
}

func TestValidate_UnsupportedKeywordNested(t *testing.T) {
	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"values": map[string]interface{}{
				"type": "array",
				"items": map[string]interface{}{
					"type": "number",
					"$ref": "#/definitions/number",
				},
			},
		},
	}

	input := map[string]interface{}{
		"values": []interface{}{1, 2, 3},
	}

	err := Validate(input, schema, "$", "$")
	if err == nil {
		t.Error("Expected error for unsupported keyword in nested schema, got nil")
		return
	}

	expectedMsg := "schema $.properties.values.items: unsupported keyword '$ref'"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error '%s', got '%s'", expectedMsg, err.Error())
	}
}

func TestValidate_ValidInput(t *testing.T) {
	schema := map[string]interface{}{
		"type":     "object",
		"required": []interface{}{"values"},
		"properties": map[string]interface{}{
			"values": map[string]interface{}{
				"type": "array",
				"items": map[string]interface{}{
					"type": "number",
				},
			},
			"multiplier": map[string]interface{}{
				"type": "number",
			},
		},
		"additionalProperties": false,
	}

	input := map[string]interface{}{
		"values":     []interface{}{1, 2, 3},
		"multiplier": 2,
	}

	if err := Validate(input, schema, "$", "$"); err != nil {
		t.Errorf("Expected valid input, got error: %v", err)
	}
}

func TestValidate_StringConstraints(t *testing.T) {
	schema := map[string]interface{}{
		"type":      "string",
		"minLength": 3,
		"maxLength": 10,
	}

	// Valid
	if err := Validate("hello", schema, "$", "$"); err != nil {
		t.Errorf("Expected valid input, got error: %v", err)
	}

	// Too short
	err := Validate("hi", schema, "$", "$")
	if err == nil {
		t.Error("Expected error for string too short, got nil")
	}

	// Too long
	err = Validate("this is too long", schema, "$", "$")
	if err == nil {
		t.Error("Expected error for string too long, got nil")
	}
}

func TestValidate_NumberConstraints(t *testing.T) {
	schema := map[string]interface{}{
		"type":    "number",
		"minimum": 0.0,
		"maximum": 100.0,
	}

	// Valid
	if err := Validate(50.0, schema, "$", "$"); err != nil {
		t.Errorf("Expected valid input, got error: %v", err)
	}

	// Too small
	err := Validate(-10.0, schema, "$", "$")
	if err == nil {
		t.Error("Expected error for number too small, got nil")
	}

	// Too large
	err = Validate(200.0, schema, "$", "$")
	if err == nil {
		t.Error("Expected error for number too large, got nil")
	}
}

func TestValidate_IntegerType(t *testing.T) {
	schema := map[string]interface{}{
		"type": "integer",
	}

	// Valid integer
	if err := Validate(42, schema, "$", "$"); err != nil {
		t.Errorf("Expected valid input, got error: %v", err)
	}

	// Invalid: float
	err := Validate(42.5, schema, "$", "$")
	if err == nil {
		t.Error("Expected error for float when integer required, got nil")
	}
}

func TestValidate_Enum(t *testing.T) {
	schema := map[string]interface{}{
		"type": "string",
		"enum": []interface{}{"red", "green", "blue"},
	}

	// Valid
	if err := Validate("red", schema, "$", "$"); err != nil {
		t.Errorf("Expected valid input, got error: %v", err)
	}

	// Invalid
	err := Validate("yellow", schema, "$", "$")
	if err == nil {
		t.Error("Expected error for value not in enum, got nil")
	}
}
