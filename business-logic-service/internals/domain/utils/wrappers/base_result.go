package wrappers

type BaseResult[T any] struct {
	Data         T
	Success      bool
	ErrorMessage *string
}

func NewSuccessBaseResult[T any](data T) BaseResult[T] {
	return BaseResult[T]{
		Data:         data,
		Success:      true,
		ErrorMessage: nil,
	}
}

func NewErrorBaseResult[T any](err string) BaseResult[T] {
	var zero T
	return BaseResult[T]{
		Data:         zero,
		Success:      false,
		ErrorMessage: &err,
	}
}
