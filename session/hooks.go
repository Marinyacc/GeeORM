package session

import (
	"geeorm/log"
	"reflect"
)

// Hooks constants — method names that a model can implement to receive
// lifecycle callbacks from Session operations.
const (
	BeforeQuery  = "BeforeQuery"
	AfterQuery   = "AfterQuery"
	BeforeUpdate = "BeforeUpdate"
	AfterUpdate  = "AfterUpdate"
	BeforeDelete = "BeforeDelete"
	AfterDelete  = "AfterDelete"
	BeforeInsert = "BeforeInsert"
	AfterInsert  = "AfterInsert"
)

// CallMethod calls the named hook method on the model (or on the provided
// value). The method signature must be: func(*Session) error.
// If the method doesn't exist or the model is nil, this is a no-op.
func (s *Session) CallMethod(method string, value interface{}) {
	refTable := s.RefTable()
	if refTable == nil || refTable.Model == nil {
		return
	}

	fm := reflect.ValueOf(refTable.Model).MethodByName(method)
	if value != nil {
		fm = reflect.ValueOf(value).MethodByName(method)
	}

	if !fm.IsValid() {
		return
	}

	param := []reflect.Value{reflect.ValueOf(s)}
	results := fm.Call(param)
	if len(results) > 0 {
		if err, ok := results[0].Interface().(error); ok && err != nil {
			log.Error(err)
		}
	}
}
