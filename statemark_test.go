package main

import (
	"reflect"
	"testing"
)

// The hot fields are the app's: a name mistyped would leave a field the
// keys do not follow to a nudge.
func TestHotFieldsAreTheApps(t *testing.T) {
	ty := reflect.TypeFor[app]()
	for name := range hotFields {
		if _, ok := ty.FieldByName(name); !ok {
			t.Errorf("no field %q", name)
		}
	}
}
