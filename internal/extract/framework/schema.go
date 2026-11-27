package framework

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

func (f *Framework) schema(kind model.EntityKind, entity any) (reflect.Value, error) {
	v := reflect.ValueOf(entity)

	method, fieldName := reflect.Value{}, "Schema"
	switch kind {
	case model.EntityKindListResource:
		method = v.MethodByName("ListResourceConfigSchema")
	case model.EntityKindFunction:
		method = v.MethodByName("Definition")
		fieldName = "Definition"
	default:
		method = v.MethodByName("Schema")
	}

	if !method.IsValid() || method.Type().NumIn() != 3 {
		return reflect.Value{}, errors.New("does not implement a supported Framework schema method")
	}

	schemaResponse := reflect.New(method.Type().In(2).Elem())
	method.Call([]reflect.Value{
		reflect.ValueOf(f.ctx),
		reflect.Zero(method.Type().In(1)),
		schemaResponse,
	})

	schema := schemaResponse.Elem().FieldByName(fieldName)
	if !schema.IsValid() {
		return reflect.Value{}, fmt.Errorf("schema response has no `%s` field", fieldName)
	}

	return schema, nil
}

func (f *Framework) schemaDescription(schema reflect.Value) string {
	// TODO: should MarkdownDescription take precedence? Or configurable?
	for _, fieldName := range []string{"Description", "MarkdownDescription"} {
		field := schema.FieldByName(fieldName)
		if field.IsValid() && field.Kind() == reflect.String && field.String() != "" {
			return field.String()
		}
	}
	return ""
}

func (f *Framework) name(kind model.EntityKind, entity any, providerTypeName string) (string, error) {
	v := reflect.ValueOf(entity)
	method := v.MethodByName("Metadata")
	if !method.IsValid() || method.Type().NumIn() != 3 {
		return "", errors.New("does not implement Framework Metadata")
	}

	request := reflect.New(method.Type().In(1)).Elem()
	response := reflect.New(method.Type().In(2).Elem())
	if field := request.FieldByName("ProviderTypeName"); field.IsValid() && field.CanSet() && field.Kind() == reflect.String {
		field.SetString(providerTypeName)
	}

	method.Call([]reflect.Value{reflect.ValueOf(f.ctx), request, response})

	name := response.Elem().FieldByName("TypeName")
	if kind == model.EntityKindFunction {
		name = response.Elem().FieldByName("Name")
	}

	if !name.IsValid() || name.String() == "" {
		return "", errors.New("framework entity returned an empty type name")
	}

	return name.String(), nil
}
