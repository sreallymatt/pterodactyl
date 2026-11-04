package framework

import (
	"fmt"
	"reflect"
)

func (f *Framework) validatorDescriptions(value reflect.Value) []string {
	return f.descriptions(value, "Validators", "Validation")
}

func (f *Framework) planModifierDescriptions(value reflect.Value) []string {
	return f.descriptions(value, "PlanModifiers", "Plan modifier")
}

func (f *Framework) descriptions(value reflect.Value, field, prefix string) []string {
	items := value.FieldByName(field)
	if !items.IsValid() || items.Kind() != reflect.Slice {
		return nil
	}

	result := make([]string, 0, items.Len())
	for i := range items.Len() {
		item := items.Index(i)
		if f.isNil(item) {
			continue
		}

		if item.Kind() == reflect.Interface {
			item = item.Elem()
		}

		if !item.IsValid() || f.isNil(item) {
			continue
		}

		description := f.stringContext(item, "Description")
		if description == "" {
			description = f.stringContext(item, "MarkdownDescription")
		}

		if description == "" {
			description = fmt.Sprintf("%T", item.Interface())
		}
		result = append(result, prefix+": "+description)
	}

	return result
}
