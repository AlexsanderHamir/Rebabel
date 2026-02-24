# Block Validation

## 2026-02-23

### Schema Validator (`pkg/validator`)
- ✅ Supports 6 types: object, array, string, number, integer, boolean
- ✅ Any type can be used at root level (not just objects)
- ✅ Whitelist approach: only supported keywords allowed
- ✅ Recursive validation of nested structures
- ✅ Clear JSONPath-like error reporting (e.g., `input $.values[1]: expected number, got string`)

### Config Parser (`pkg/config`)
- ✅ Parse `rebabel.yaml` config files (YAML → typed Go structs)
- ✅ Validate config structure (required fields, unique block names)
- ✅ Find blocks by name

### CLI (`cmd/rebabel`)
- ✅ `validate-input` command: validates input JSON against block's input_schema
- ✅ `validate-output` command: validates output JSON against block's output_schema
- ✅ Shared validation logic

### Testing & Documentation
- ✅ Unit tests for config parsing and validation
- ✅ Unit tests for all validator scenarios (missing required, wrong type, additionalProperties, array items, unsupported keywords)
- ✅ Integration test demonstrating end-to-end workflow
- ✅ Comprehensive README for validator package

### Test Data
- ✅ Clean testdata directory with essential test files
- ✅ Examples showing different root types (object, array)

## Scope (MVP)
- ✅ Parsing + Validation + clear error reporting
