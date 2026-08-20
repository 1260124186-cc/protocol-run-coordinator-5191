package model

import "fmt"

type ErrorCode string

const (
	CodeInvalid    ErrorCode = "invalid"
	CodeNotFound   ErrorCode = "not_found"
	CodeConflict   ErrorCode = "conflict"
	CodeTransition ErrorCode = "invalid_transition"
	CodeIncomplete ErrorCode = "incomplete"
)

type DomainError struct {
	Code    ErrorCode
	Message string
	Field   string
}

func (err *DomainError) Error() string {
	if err.Field == "" {
		return string(err.Code) + ": " + err.Message
	}
	return fmt.Sprintf("%s: %s (%s)", err.Code, err.Message, err.Field)
}

func Invalid(field, message string) error {
	return &DomainError{Code: CodeInvalid, Field: field, Message: message}
}

func NotFound(kind, id string) error {
	return &DomainError{Code: CodeNotFound, Message: kind + " " + id + " was not found"}
}

// Conflict 构造冲突错误，用于重复参与者或批量导入中的重复步骤
func Conflict(message string) error {
	return &DomainError{Code: CodeConflict, Message: message}
}

func Transition(message string) error {
	return &DomainError{Code: CodeTransition, Message: message}
}

func Incomplete(message string) error {
	return &DomainError{Code: CodeIncomplete, Message: message}
}

func ErrorCodeOf(err error) ErrorCode {
	if domain, ok := err.(*DomainError); ok {
		return domain.Code
	}
	return CodeInvalid
}
