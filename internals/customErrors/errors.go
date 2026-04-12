package customerrors

import "errors"

var ErrInternal = errors.New("service is unavailable, internal error")
