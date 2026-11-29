package contract

import "regexp"

type Kind uint8

const (
	Any Kind = iota
	String
	Integer
	Boolean
	Null
	ObjectKind
	Array
)

type Shape struct {
	Kind                                 Kind
	Members                              []Member
	Open                                 bool
	Items                                *Shape
	Unique, Nullable                     bool
	Enum                                 []string
	Pattern                              *regexp.Regexp
	MinLen, MaxLen, Min, Max             int64
	HasMinLen, HasMaxLen, HasMin, HasMax bool
	Version                              bool
	Check                                func(obj *Object) *Refusal
}
type Member struct {
	Name     string
	Shape    *Shape
	Required bool
}
type Object struct {
	Fields []Field
	path   *jsonPath
}
type Field struct {
	Name  string
	Value any
}
