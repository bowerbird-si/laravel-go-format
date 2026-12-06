package carbon

// compatibilityError preserves diagnostic wording used by the conformance contract.
type compatibilityError string

func (e compatibilityError) Error() string { return string(e) }
