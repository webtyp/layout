package crudview

import (
	"webtyp.com/model"
	"webtyp.com/view"
)

// allows reports whether can lets the person do action on the records of p; a nil can allows nothing.
func allows(can func(model.Resource, model.Action) bool, p view.Presenter, action model.Action) bool {
	return can != nil && can(model.Resource(p.Record().ModelName()), action)
}

// saver is the presenter's create, when the person may create.
func (v *CrudView) saver() (view.Saver, bool) {
	s, ok := v.Presenter.(view.Saver)
	return s, ok && allows(v.can, v.Presenter, model.Create)
}

// updater is the presenter's edit, when the person may edit.
func (v *CrudView) updater() (view.Updater, bool) {
	u, ok := v.Presenter.(view.Updater)
	return u, ok && allows(v.can, v.Presenter, model.Update)
}

// deleter is the presenter's delete, when the person may delete.
func (v *CrudView) deleter() (view.Deleter, bool) {
	d, ok := v.Presenter.(view.Deleter)
	return d, ok && allows(v.can, v.Presenter, model.Delete)
}
