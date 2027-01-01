package bcrypt

import "errors"

var ErrValueTooLong = errors.New("bcrypt: value too long, length exceeds 72 bytes")
