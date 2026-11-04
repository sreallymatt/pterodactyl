package framework

import (
	"reflect"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

const (
	frameworkTimeoutsField             = "timeouts"
	frameworkResourceTimeoutsPackage   = "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	frameworkDataSourceTimeoutsPackage = "github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
)

func (f *Framework) timeouts(schema reflect.Value, entity *model.Entity) {
	for _, fieldName := range []string{"Attributes", "Blocks"} {
		fields := schema.FieldByName(fieldName)
		if !fields.IsValid() || fields.Kind() != reflect.Map {
			continue
		}

		field := f.timeoutValue(fields.MapIndex(reflect.ValueOf(frameworkTimeoutsField)))
		if !field.IsValid() {
			continue
		}

		typeValue := f.call(field, "GetType")
		if !typeValue.IsValid() {
			typeValue = f.call(field, "Type")
		}

		typeValue = f.timeoutValue(typeValue)
		if !typeValue.IsValid() {
			continue
		}

		switch typeValue.Type().PkgPath() {
		case frameworkResourceTimeoutsPackage, frameworkDataSourceTimeoutsPackage:
		default:
			continue
		}

		for _, attr := range entity.Attributes.Items {
			if attr.Name != frameworkTimeoutsField || attr.Nested == nil {
				continue
			}

			for _, operation := range []string{model.TimeoutCreate, model.TimeoutRead, model.TimeoutUpdate, model.TimeoutDelete} {
				for _, child := range attr.Nested.Items {
					if child.Name == operation {
						entity.Timeouts = append(entity.Timeouts, model.Timeout{Operation: operation})
					}
				}
			}

			if len(entity.Timeouts) > 0 {
				entity.TimeoutsAttribute = attr.Name
			}
		}
	}
}

func (f *Framework) timeoutValue(value reflect.Value) reflect.Value {
	for value.IsValid() && (value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer) {
		if value.IsNil() {
			return reflect.Value{}
		}

		value = value.Elem()
	}

	return value
}
