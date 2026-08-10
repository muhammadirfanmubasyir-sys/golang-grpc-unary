package repository

import "errors"

var (
	ErrNotFound = errors.New("person not found")
	ErrAlreadyExists = errors.New("person already exists")
)
