package domain

type Team struct {
	TeamName string
	Members  []TeamMember
}

type TeamMember struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}
