package tools

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

func Validate(val interface{}) map[string][]string {
	v := reflect.ValueOf(val)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return map[string][]string{
			"": {"Validate: expected a struct or pointer to struct"},
		}
	}

	errors := make(map[string][]string)

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := v.Type().Field(i)
		tag := fieldType.Tag.Get("validate")

		if tag == "" {
			continue
		}

		rules := strings.Split(tag, ",")

		for _, rule := range rules {
			if rule == "required" {
				if field.IsZero() {
					errors[fieldType.Tag.Get("json")] = append(errors[fieldType.Tag.Get("json")], "is required")
					break
				}
			}
			if rule == "integer" {
				if !(field.Kind() == reflect.Uint) {
					errors[fieldType.Tag.Get("json")] = append(errors[fieldType.Tag.Get("json")],
						"field must be type of integer")
				}
			}
			if strings.HasPrefix(rule, "min=") {
				min, err := strconv.Atoi(strings.TrimPrefix(rule, "min="))
				if err != nil {
					continue
				}
				if field.Kind() == reflect.String {
					if len(field.String()) < min {
						errors[fieldType.Tag.Get("json")] = append(errors[fieldType.Tag.Get("json")],
							"must be at least "+strconv.Itoa(min)+" characters")
					}
				}
			}
			if strings.HasPrefix(rule, "max=") {
				max, err := strconv.Atoi(strings.TrimPrefix(rule, "max="))
				if err != nil {
					continue
				}
				if field.Kind() == reflect.String {
					if len(field.String()) > max {
						errors[fieldType.Tag.Get("json")] = append(errors[fieldType.Tag.Get("json")],
							"must be less than "+strconv.Itoa(max)+" characters")
					}
				}
			}
			if rule == "email" {
				if field.Kind() == reflect.String {
					emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`)
					if !emailRegex.MatchString(field.String()) {
						errors[fieldType.Tag.Get("json")] = append(errors[fieldType.Tag.Get("json")], "is not a valid email")
					}
				}
			}
		}
	}

	if len(errors) == 0 {
		return nil
	}
	return errors
}
