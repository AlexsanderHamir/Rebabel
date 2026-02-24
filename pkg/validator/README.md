# Validator Package

JSON Schema validator for Rebabel block inputs and outputs. Implements a strict subset of JSON Schema Draft 7 with clear, JSONPath-like error reporting.

## Supported Types

The validator supports six JSON Schema types. **Any type can be used at the root level** or nested within other types:

- **`object`**: JSON objects with named properties
- **`array`**: JSON arrays with item schemas
- **`string`**: Text values
- **`number`**: Floating-point numbers
- **`integer`**: Whole numbers (validated separately from number)
- **`boolean`**: True/false values

### Root-Level Type Examples

**Object at root** (most common for block I/O):
```yaml
input_schema:
  type: object
  properties:
    values: {type: array, items: {type: number}}
```
Validates: `{"values": [1, 2, 3]}`

**Array at root**:
```yaml
input_schema:
  type: array
  items: {type: number}
```
Validates: `[1, 2, 3]`

**Primitive at root**:
```yaml
input_schema:
  type: string
  minLength: 1
```
Validates: `"hello"`

## Supported Keywords

### Object Keywords
- **`properties`**: Map of property names to their schemas
- **`required`**: Array of required property names
- **`additionalProperties`**: Boolean (false = reject unknown properties)

### Array Keywords
- **`items`**: Single schema that applies to all array items

### Primitive Constraints
- **`enum`**: Array of allowed values (applies to all types)
- **`minimum`/`maximum`**: Number/integer constraints
- **`minLength`/`maxLength`**: String constraints

## Keyword Validation

Only the keywords listed above are supported. **Any other keyword in the schema will cause validation to fail** with:

```
schema <path>: unsupported keyword '<keyword>'
```

This ensures strict validation and prevents use of unsupported JSON Schema features.

## Error Reporting

Errors use JSONPath-like locations for both input and schema:

```
input <inputPath>: <error description>
schema <schemaPath>: <error description>
```

**Examples:**
- `input $.values: expected array, got string`
- `input $: missing required property 'values'`
- `input $.values[1]: expected number, got string`
- `schema $.properties.values.items: unsupported keyword '$ref'`

## Usage

```go
import "github.com/AlexsanderHamir/rebabel/pkg/validator"

schema := map[string]interface{}{
    "type": "object",
    "required": []interface{}{"values"},
    "properties": map[string]interface{}{
        "values": map[string]interface{}{
            "type": "array",
            "items": map[string]interface{}{"type": "number"},
        },
    },
}

input := map[string]interface{}{
    "values": []interface{}{1, 2, 3},
}

err := validator.Validate(input, schema, "$", "$")
```

### Function Signature

```go
func Validate(value interface{}, schema map[string]interface{}, inputPath string, schemaPath string) error
```

- `value`: JSON value to validate (any Go type representing JSON)
- `schema`: JSON Schema as `map[string]interface{}`
- `inputPath`: JSONPath for error reporting (start with `"$"`)
- `schemaPath`: JSONPath for schema location in errors (start with `"$"`)

Returns `nil` on success, or an error with location information.

## Examples

### Object with Required Properties

```go
schema := map[string]interface{}{
    "type": "object",
    "required": []interface{}{"name"},
    "properties": map[string]interface{}{
        "name": map[string]interface{}{"type": "string"},
    },
}
// Valid: {"name": "Alice"}
// Invalid: {} → "input $: missing required property 'name'"
```

### Array with Item Schema

```go
schema := map[string]interface{}{
    "type": "array",
    "items": map[string]interface{}{"type": "number"},
}
// Valid: [1, 2, 3]
// Invalid: [1, "two", 3] → "input $[1]: expected number, got string"
```

### Additional Properties

```go
schema := map[string]interface{}{
    "type": "object",
    "properties": map[string]interface{}{
        "name": map[string]interface{}{"type": "string"},
    },
    "additionalProperties": false,
}
// Valid: {"name": "Alice"}
// Invalid: {"name": "Alice", "extra": "field"} → "input $.extra: additional property not allowed"
```

### Nested Structures

```go
schema := map[string]interface{}{
    "type": "object",
    "properties": map[string]interface{}{
        "user": map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "name": map[string]interface{}{"type": "string"},
            },
        },
    },
}
// Valid: {"user": {"name": "Alice"}}
// Invalid: {"user": {"name": 123}} → "input $.user.name: expected string, got int"
```

## Notes

- **Strict**: Rejects unsupported keywords immediately
- **Recursive**: Fully validates nested objects and arrays
- **Type-aware**: Handles YAML/JSON type coercion (int, int64, float64, etc.)
