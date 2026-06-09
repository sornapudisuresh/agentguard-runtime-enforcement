package authorization

import "errors"

var (
	ErrInvalidRequest = errors.New("user, action, and resource are required")
)
