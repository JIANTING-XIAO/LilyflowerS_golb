package utils

func NormalizePage(page int) int {
	if page < 1 {
		return 1
	}
	return page
}

func NormalizePageSize(pageSize, max int) int {
	if pageSize <= 0 {
		return 10
	}
	if pageSize > max {
		return max
	}
	return pageSize
}
