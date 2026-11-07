package wrappers

type SearchQuery struct {
	SearchTerm string
	PageNumber int
	PageSize   int
}

func NewSearchQuery(searchTerm string, pageNumber, pageSize int) *SearchQuery {
	return &SearchQuery{
		SearchTerm: searchTerm,
		PageNumber: pageNumber,
		PageSize:   pageSize,
	}
}

func (sq *SearchQuery) Normalize() {
	if sq.PageNumber < 1 {
		sq.PageNumber = 1
	}
	if sq.PageSize < 1 {
		sq.PageSize = 10
	}
}
