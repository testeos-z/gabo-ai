package proofdoc

// Rows returns the rows of the first table of b with the ten proof columns,
// keyed by the lower-cased column names, and false when b has no such table.
// The proof check and the review plan read rows with it (intent 0048 S1).
func Rows(b []byte) ([]map[string]string, bool) {
	return table(b)
}
