package storage

import "errors"

var (

	ErrUserNotFound = errors.New("user not found")
	
	
	ErrUserAlreadyExists = errors.New("user already exists")
	
	
	ErrDataEntryNotFound = errors.New("data entry not found")
	
	
	ErrDataEntryAlreadyExists = errors.New("data entry with this name already exists")
	
	
	ErrInvalidCredentials = errors.New("invalid credentials")
	

	ErrVersionConflict = errors.New("version conflict")
)
