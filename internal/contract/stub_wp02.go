package contract

import "net/url"

func (*Object) Get(string) (any, bool)                                         { panic(ErrNotBuilt) }
func (*Object) Has(string) bool                                                { panic(ErrNotBuilt) }
func (*Object) Pointer(string) string                                          { panic(ErrNotBuilt) }
func Decode([]byte, *Shape) (any, *Refusal)                                    { panic(ErrNotBuilt) }
func DecodeQuery(url.Values, *Shape) (map[string]string, *Refusal)             { panic(ErrNotBuilt) }
func DecodeWithReport([]byte, *Shape, func(*Refusal) *Refusal) (any, *Refusal) { panic(ErrNotBuilt) }
func Canonical(any) ([]byte, error)                                            { return nil, ErrNotBuilt }
func IntentSHA256(string, []byte) (string, error)                              { return "", ErrNotBuilt }
