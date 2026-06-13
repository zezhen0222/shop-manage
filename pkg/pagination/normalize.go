// Package pagination provides helpers to normalize pagination parameters.
package pagination

// NormalizePage clamps page/pageSize to safe defaults:
//   - page must be >= 1 (defaults to 1)
//   - pageSize must be in [1, 100] (defaults to 10)
func NormalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}
	return page, pageSize
}
