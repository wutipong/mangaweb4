package server

// totalPages returns how many pages are needed to show count items.
// A non-positive itemPerPage means that all items are returned in a single page.
func totalPages(count int, itemPerPage int32) int32 {
	if count <= 0 {
		return 0
	}

	if itemPerPage <= 0 {
		return 1
	}

	return int32((count + int(itemPerPage) - 1) / int(itemPerPage))
}
