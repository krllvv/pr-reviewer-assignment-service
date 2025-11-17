package handlers

import (
	"avitotech-task-autumn2025/internal/domain"
	"avitotech-task-autumn2025/internal/usecase"
	"encoding/json"
	"github.com/google/uuid"
	"net/http"
)

type PullRequestHandler struct {
	pullRequestService *usecase.PullRequestService
}

func NewPullRequestHandler(pullRequestService *usecase.PullRequestService) *PullRequestHandler {
	return &PullRequestHandler{
		pullRequestService: pullRequestService,
	}
}

type CreatePRRequest struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
}

type MergePRRequest struct {
	PullRequestID string `json:"pull_request_id"`
}

type ReassignPRRequest struct {
	PullRequestID string `json:"pull_request_id"`
	OldUserID     string `json:"old_user_id"`
}

func (h *PullRequestHandler) CreatePR(w http.ResponseWriter, r *http.Request) {
	var req CreatePRRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidRequest)
		return
	}

	prID, err := uuid.Parse(req.PullRequestID)
	if err != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidPRID)
		return
	}

	authorID, err := uuid.Parse(req.AuthorID)
	if err != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidAuthorID)
		return
	}

	pr, err := h.pullRequestService.Create(r.Context(), prID, req.PullRequestName, authorID)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, map[string]interface{}{
		"pr": pr,
	})
}

func (h *PullRequestHandler) MergePR(w http.ResponseWriter, r *http.Request) {
	var req MergePRRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidRequest)
		return
	}

	prID, err := uuid.Parse(req.PullRequestID)
	if err != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidPRID)
		return
	}

	pr, err := h.pullRequestService.Merge(r.Context(), prID)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"pr": pr,
	})
}

func (h *PullRequestHandler) ReassignPR(w http.ResponseWriter, r *http.Request) {
	var req ReassignPRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidRequest)
		return
	}

	prID, err := uuid.Parse(req.PullRequestID)
	if err != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidPRID)
		return
	}

	oldUserID, err := uuid.Parse(req.OldUserID)
	if err != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidOldUserID)
		return
	}

	pr, newReviewerID, err := h.pullRequestService.Reassign(r.Context(), prID, oldUserID)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"pr":          pr,
		"replaced_by": newReviewerID,
	})
}
