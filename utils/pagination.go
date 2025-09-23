package utils

func PaginationResponse(data interface{}, total int64, perPage, currentPage int) map[string]interface{} {
	return map[string]interface{}{
		"data":         data,
		"total":        total,
		"per_page":     perPage,
		"current_page": currentPage,
		"last_page":    int((total + int64(perPage) - 1) / int64(perPage)),
		"from":         (currentPage-1)*perPage + 1,
		"to":           currentPage * perPage,
	}
}