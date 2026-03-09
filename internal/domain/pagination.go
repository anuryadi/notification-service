package domain

type Pagination struct {
	CurrentPage int   `json:"current_page"`
	NextPage    int   `json:"next_page"`
	PrevPage    int   `json:"prev_page"`
	TotalPages  int   `json:"total_pages"`
	TotalData   int64 `json:"total_data"`
	Limit       int   `json:"limit"`
}

func NewPagination(page, limit int, totalData int64) *Pagination {
	totalPages := int((totalData + int64(limit) - 1) / int64(limit))

	nextPage := 0
	if page < totalPages {
		nextPage = page + 1
	}

	prevPage := 0
	if page > 1 {
		prevPage = page - 1
	}

	return &Pagination{
		CurrentPage: page,
		NextPage:    nextPage,
		PrevPage:    prevPage,
		TotalPages:  totalPages,
		TotalData:   totalData,
		Limit:       limit,
	}
}
