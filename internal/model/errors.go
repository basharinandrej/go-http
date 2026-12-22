package model

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
)

type ValidationError struct {
	Field string
	Message string
}

func (e *ValidationError) Error() string{
	return fmt.Sprintf("Ошибка в поле %s : %v", e.Field, e.Message)
}