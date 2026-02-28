package errs

import "errors"

// --------------------------------------------------------------------|

var ErrUserNotFound = errors.New("user not found")
var ErrWrongLoginData = errors.New("wrong login or password")

var ErrSessionNotFound = errors.New("session not found")

var (
	ErrSessionExpired = errors.New("session expired")
	ErrNicknameExists = errors.New("nickname already exists")
	ErrEmailExists    = errors.New("email already exists")
)

var ErrPostNotFound = errors.New("post not found")

var ErrReactionNotFound = errors.New("reaction not found")

var ErrCategoryNotExist = errors.New("category not exist")

var ErrCommentNotExist = errors.New("comment not exist")

var ErrMessageNotFound = errors.New("message not found")

var ErrDialogNotFound = errors.New("dialog not found")

// --------------------------------------------------------------------|
