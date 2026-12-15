package utils

import (
	"errors"
	"reflect"
)

// VisitConfigFields renders tagged fields in declaration order for the bot
// command and admin view. ID sets are represented by their keys alone.
func VisitConfigFields(cfg any, skip map[string]bool, visit func(key, value string)) error {
	v := reflect.Indirect(reflect.ValueOf(cfg))
	if !v.IsValid() {
		return errors.New("Input is a nil pointer")
	}
	if v.Kind() != reflect.Struct {
		return errors.New("Input must be a struct or pointer to struct")
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		key := t.Field(i).Tag.Get("json")
		if key == "" || key == "-" || skip[key] {
			continue
		}
		value := v.Field(i).Interface()
		switch key {
		case "allowed_user_ids", "allowed_group_ids", "admin_user_ids":
			visit(key, MapKeysToString(value))
		default:
			visit(key, ValueToString(value))
		}
	}
	return nil
}
