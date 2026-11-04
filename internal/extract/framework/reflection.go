package framework

import "reflect"

func (f *Framework) string(value reflect.Value, method string) string {
	result := f.call(value, method)
	if result.IsValid() && result.Kind() == reflect.String {
		return result.String()
	}
	return ""
}

func (f *Framework) stringContext(value reflect.Value, method string) string {
	result := f.callContext(value, method)
	if result.IsValid() && result.Kind() == reflect.String {
		return result.String()
	}
	return ""
}

func (f *Framework) bool(value reflect.Value, method string) bool {
	result := f.call(value, method)
	return result.IsValid() && result.Kind() == reflect.Bool && result.Bool()
}

func (f *Framework) call(value reflect.Value, method string) reflect.Value {
	methodValue := value.MethodByName(method)
	if !methodValue.IsValid() || methodValue.Type().NumIn() != 0 || methodValue.Type().NumOut() != 1 {
		return reflect.Value{}
	}
	return methodValue.Call(nil)[0]
}

func (f *Framework) callContext(value reflect.Value, method string) reflect.Value {
	methodValue := value.MethodByName(method)
	if !methodValue.IsValid() || methodValue.Type().NumIn() != 1 || methodValue.Type().NumOut() != 1 {
		return reflect.Value{}
	}
	return methodValue.Call([]reflect.Value{
		reflect.ValueOf(f.ctx),
	})[0]
}

func (f *Framework) isNil(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
