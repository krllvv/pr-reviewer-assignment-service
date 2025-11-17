package handlers

import (
	"avitotech-task-autumn2025/internal/domain"
	"avitotech-task-autumn2025/internal/usecase"
	"encoding/json"
	"github.com/google/uuid"
	"net/http"
)

type UserHandler struct {
	userService *usecase.UserService
}

func NewUserHandler(userService *usecase.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

type SetIsActiveRequest struct {
	UserID   string `json:"user_id"`
	IsActive bool   `json:"is_active"`
}

func (h *UserHandler) SetIsActive(w http.ResponseWriter, r *http.Request) {
	var req SetIsActiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidRequest)
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidUserID)
		return
	}

	user, err := h.userService.SetIsActive(r.Context(), userID, req.IsActive)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"user": user,
	})
}

func (h *UserHandler) GetReview(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, emptyUserID)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidUserID)
		return
	}

	prs, err := h.userService.GetReviewPRs(r.Context(), userID)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	prShorts := make([]domain.PullRequestShort, len(prs))
	for i, pr := range prs {
		prShorts[i] = domain.PullRequestShort{
			PullRequestID:   pr.PullRequestID,
			PullRequestName: pr.PullRequestName,
			AuthorID:        pr.AuthorID,
			Status:          pr.Status,
		}
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":       userID,
		"pull_requests": prShorts,
	})
}
