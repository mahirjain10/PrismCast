package domain

import "errors"

var (
	ErrUserNotFound           = errors.New("user not found")
	ErrWhileCreatingUser      = errors.New("auth: error while creating user")
	ErrUnexpectedRowsAffected = errors.New("unexpected rows affected")
	ErrUserAlreadyRegistered  = errors.New("user already registered")
	ErrPasswordMismatch       = errors.New("password mismatch")
)
