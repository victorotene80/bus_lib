package bus

import "errors"

var (
	ErrNilMiddleware            = errors.New("bus: nil middleware")
	ErrRegistryFrozen           = errors.New("bus: registry frozen")
	ErrNilHandler               = errors.New("bus: nil handler")
	ErrNilMessage               = errors.New("bus: nil message")
	ErrInvalidMessageID         = errors.New("bus: invalid message id")
	ErrHandlerAlreadyRegistered = errors.New("bus: handler already registered")
	ErrHandlerNotFound          = errors.New("bus: handler not found")
	ErrResponseTypeMismatch     = errors.New("bus: response type mismatch")
)
