package crudview

import "webtyp.com/model"

// everyoneCan is a person who may do everything: the tests that are not about permissions.
func everyoneCan(model.Resource, model.Action) bool { return true }
