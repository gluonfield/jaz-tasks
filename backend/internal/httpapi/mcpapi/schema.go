package mcpapi

import (
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
)

func inputSchema[T any]() *jsonschema.Schema {
	schema, err := jsonschema.For[T](&jsonschema.ForOptions{TypeSchemas: map[reflect.Type]*jsonschema.Schema{
		reflect.TypeFor[map[string]any](): {Type: "object"},
	}})
	if err != nil {
		panic(err)
	}
	concreteInputTypes(schema)
	return schema
}

// Antigravity requires concrete types; required controls input optionality.
func concreteInputTypes(schema *jsonschema.Schema) {
	if len(schema.Types) == 2 && schema.Types[0] == "null" {
		schema.Type, schema.Types = schema.Types[1], nil
	}
	for _, property := range schema.Properties {
		concreteInputTypes(property)
	}
	if schema.Items != nil {
		concreteInputTypes(schema.Items)
	}
	if schema.AdditionalProperties != nil {
		concreteInputTypes(schema.AdditionalProperties)
	}
}
