//go:build !solution

package exercise

// ExactTotal returns the "total" number from the JSON object in data, as the exact
// text it was written with. A float64 would round large integers, so the number is
// kept as a json.Number. If the object has no "total", it returns "" and a nil
// error. If data is not valid JSON, it returns the error.
func ExactTotal(data []byte) (string, error) {
	// TODO: implement
	return "", nil
}
