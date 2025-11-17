package handlers

import (
	"avitotech-task-autumn2025/internal/domain"
	"encoding/json"
	"errors"
	"net/http"
)

const (
	invalidRequest      = "invalid request body"
	invalidUserID       = "invalid user_id format"
	invalidOldUserID    = "invalid old_user_id format"
	invalidPRID         = "invalid pull_request_id format"
	invalidAuthorID     = "invalid author_id format"
	emptyTeamName       = "team_name is required"
	emptyUserID         = "user_id is required"
	internalServerError = "internal server error"
)

type ErrorResponse struct {
	Error ErrorInfo `json:"error"`
}

type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func WriteJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func WriteError(w http.ResponseWriter, statusCode int, code domain.ErrorCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{
		Error: ErrorInfo{
			Code:    string(code),
			Message: message,
		},
	})
}

func HandleServiceError(w http.ResponseWriter, err error) {
	var domainErr *domain.DomainError
	if errors.As(err, &domainErr) {
		status := http.StatusInternalServerError
		switch domainErr.ErrorCode {
		case domain.ErrCodeNotFound:
			status = http.StatusNotFound
		case domain.ErrCodeTeamExists:
			status = http.StatusBadRequest
		case domain.ErrCodePRMerged, domain.ErrCodeNotAssigned, domain.ErrCodeNoCandidate, domain.ErrCodePRExists:
			status = http.StatusConflict
		}
		WriteError(w, status, domainErr.ErrorCode, domainErr.Message)
		return
	}
	WriteError(w, http.StatusInternalServerError, domain.ErrCodeNotFound, internalServerError)
}
