package contract

func (*Object) Get(string) (any, bool)                                         { panic(ErrNotBuilt) }
func (*Object) Has(string) bool                                                { panic(ErrNotBuilt) }
func (*Object) Pointer(string) string                                          { panic(ErrNotBuilt) }
func Decode([]byte, *Shape) (any, *Refusal)                                    { panic(ErrNotBuilt) }
func DecodeWithReport([]byte, *Shape, func(*Refusal) *Refusal) (any, *Refusal) { panic(ErrNotBuilt) }
func Canonical(any) ([]byte, error)                                            { return nil, ErrNotBuilt }
func IntentSHA256(string, []byte) (string, error)                              { return "", ErrNotBuilt }

// DecodeQuery takes URL.RawQuery so parse errors, repeated names and wire order
// survive validation. Malformed query syntax is request_invalid at "" with
// reason format. Member type and format checks use wire order. The result map
// is built only on success.
func DecodeQuery(rawQuery string, shape *Shape) (map[string]string, *Refusal) {
	panic(ErrNotBuilt)
}
