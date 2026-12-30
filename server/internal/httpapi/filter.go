package httpapi

import (
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"
)

type filters struct {
	values url.Values
}

func readFilters(r *http.Request, names ...string) (filters, error) {
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return filters{}, badRequest("the filters could not be read")
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if !slices.Contains(names, name) {
			return filters{}, badRequest("%q is not a filter here", name)
		}
		if len(values[name]) > 1 {
			return filters{}, badRequest("%s can only be given once", name)
		}
		if !isPlainText(values.Get(name)) {
			return filters{}, badRequest("%s has characters that are not allowed", name)
		}
	}
	return filters{values: values}, nil
}

func isPlainText(value string) bool {
	return utf8.ValidString(value) && !strings.ContainsRune(value, 0)
}

func (f filters) text(name string) *string {
	if !f.values.Has(name) {
		return nil
	}
	value := f.values.Get(name)
	return &value
}

func (f filters) oneOf[Choice ~string](name string, allowed ...Choice) (*Choice, error) {
	value := f.text(name)
	if value == nil {
		return nil, nil
	}
	choice := Choice(*value)
	if !slices.Contains(allowed, choice) {
		return nil, badRequest("%s must be %s", name, joinChoices(allowed))
	}
	return &choice, nil
}

func joinChoices[Choice ~string](choices []Choice) string {
	names := make([]string, len(choices))
	for i, choice := range choices {
		names[i] = string(choice)
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " or " + names[last]
}
