package wrappers

type PagedResult[T any] struct {
	Data         []T
	TotalCount   int64
	PageNumber   int
	PageSize     int
	Success      bool
	ErrorMessage *string
}

func NewPagedResult[T any](data []T, totalCount int64, pageNumber int, pageSize int, success bool, errorMessage *string) PagedResult[T] {
	return PagedResult[T]{
		Data:         data,
		TotalCount:   totalCount,
		PageNumber:   pageNumber,
		PageSize:     pageSize,
		Success:      success,
		ErrorMessage: errorMessage,
	}
}

func NewErrorPagedResult[T any](pageNumber, pageSize int, err string) PagedResult[T] {
	return PagedResult[T]{
		Data:         nil,
		TotalCount:   0,
		PageNumber:   pageNumber,
		PageSize:     pageSize,
		Success:      false,
		ErrorMessage: &err,
	}
}
