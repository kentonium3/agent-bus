package contract

// ExactlyOne refuses an object holding both or neither of two members:
// request_invalid at second (not_allowed) or at first (missing).
func ExactlyOne(first, second string) func(*Object) *Refusal {
	refuse := func(pointer, reason string) *Refusal {
		return Refuse(CodeRequestInvalid).WithData(map[string]any{"pointer": pointer, "reason": reason})
	}
	return func(obj *Object) *Refusal {
		switch {
		case obj.Has(first) && obj.Has(second):
			return refuse(obj.Pointer(second), "not_allowed")
		case !obj.Has(first) && !obj.Has(second):
			return refuse(obj.Pointer(first), "missing")
		}
		return nil
	}
}
