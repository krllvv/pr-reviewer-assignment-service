package domain

import "errors"

var (
	ErrTeamExists  = errors.New("team_name already exists")
	ErrPRExists    = errors.New("PR id already exists")
	ErrPRMerged    = errors.New("cannot reassign on merged PR")
	ErrNotAssigned = errors.New("reviewer is not assigned to this PR")
	ErrNoCandidate = errors.New("no active replacement candidate in team")
	ErrNotFound    = errors.New("resource not found")
)

type ErrorCode string

const (
	ErrCodeTeamExists  ErrorCode = "TEAM_EXISTS"
	ErrCodePRExists    ErrorCode = "PR_EXISTS"
	ErrCodePRMerged    ErrorCode = "PR_MERGED"
	ErrCodeNotAssigned ErrorCode = "NOT_ASSIGNED"
	ErrCodeNoCandidate ErrorCode = "NO_CANDIDATE"
	ErrCodeNotFound    ErrorCode = "NOT_FOUND"
)

type DomainError struct {
	ErrorCode ErrorCode
	Message   string
}

func NewDomainError(code ErrorCode, err error) *DomainError {
	return &DomainError{
		ErrorCode: code,
		Message:   err.Error(),
	}
}

func (e *DomainError) Error() string {
	return e.Message
}
