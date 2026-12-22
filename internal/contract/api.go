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

func PatternedString(expr string) *Shape {
	return &Shape{Kind: String, Pattern: regexp.MustCompile(expr)}
}

func RequiredMember(name string, shape *Shape) Member {
	return Member{Name: name, Shape: shape, Required: true}
}

type Object struct {
	Fields []Field
	path   *jsonPath
}
type Field struct {
	Name  string
	Value any
}

// HostedSeat contains the membership facts used to decide whether a suite can be disabled.
// Away is a bound session that is away: it holds the seat while Live is false (D109).
type HostedSeat struct {
	ID, Backend                         string
	Live, Away, Outstanding, Unresolved bool
}
