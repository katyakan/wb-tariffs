package handlers

import "errors"

var (
	
	ErrUnauthorized = errors.New("unauthorized")
	

	ErrInvalidRequest = errors.New("invalid request")
	

	ErrInternalServer = errors.New("internal server error")
)
