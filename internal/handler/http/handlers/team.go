package handlers

import (
	"avitotech-task-autumn2025/internal/domain"
	"avitotech-task-autumn2025/internal/usecase"
	"encoding/json"
	"github.com/google/uuid"
	"net/http"
)

type TeamHandler struct {
	teamService *usecase.TeamService
}

func NewTeamHandler(teamService *usecase.TeamService) *TeamHandler {
	return &TeamHandler{
		teamService: teamService,
	}
}

type CreateTeamRequest struct {
	TeamName string              `json:"team_name"`
	Members  []domain.TeamMember `json:"members"`
}

func (h *TeamHandler) AddTeam(w http.ResponseWriter, r *http.Request) {
	var req CreateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidRequest)
		return
	}

	members := make([]domain.TeamMember, len(req.Members))
	for i, member := range req.Members {
		_, err := uuid.Parse(member.UserID)
		if err != nil {
			WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, invalidUserID)
			return
		}

		members[i] = domain.TeamMember{
			UserID:   member.UserID,
			Username: member.Username,
			IsActive: member.IsActive,
		}
	}

	team := domain.Team{
		TeamName: req.TeamName,
		Members:  req.Members,
	}

	createdTeam, err := h.teamService.Create(r.Context(), team)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, map[string]interface{}{
		"team": createdTeam,
	})
}

func (h *TeamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		WriteError(w, http.StatusBadRequest, domain.ErrCodeNotFound, emptyTeamName)
		return
	}

	team, err := h.teamService.Get(r.Context(), teamName)
	if err != nil {
		HandleServiceError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, team)
}
