package hooktest

import (
	"reflect"

	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"
)

type allOn struct{ settingstest.Config }

func (c *allOn) BindSettings(name string, s any) {
	c.Config.BindSettings(name, s)
	switchOn(reflect.ValueOf(s).Elem())
}

func switchOn(v reflect.Value) {
	for field, value := range v.Fields() {
		switch {
		case value.Kind() == reflect.Struct:
			switchOn(value)
		case field.Name == "Enabled" && value.CanSet():
			value.SetBool(true)
		}
	}
}
