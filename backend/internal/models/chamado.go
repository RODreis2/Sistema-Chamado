package models

import "time"

type ChamadoPriority string

const (
	PriorityLow    ChamadoPriority = "low"
	PriorityMedium ChamadoPriority = "medium"
	PriorityHigh   ChamadoPriority = "high"
)

func (priority ChamadoPriority) IsValid() bool {
	switch priority {
	case PriorityLow, PriorityMedium, PriorityHigh:
		return true
	default:
		return false
	}
}

type ChamadoStatus string

const (
	StatusOpen       ChamadoStatus = "open"
	StatusInProgress ChamadoStatus = "in_progress"
	StatusResolved   ChamadoStatus = "resolved"
	StatusClosed     ChamadoStatus = "closed"
)

func (status ChamadoStatus) IsValid() bool {
	switch status {
	case StatusOpen, StatusInProgress, StatusResolved, StatusClosed:
		return true
	default:
		return false
	}
}

func (status ChamadoStatus) IsOpenForAssignment() bool {
	return status == StatusOpen || status == StatusInProgress
}

type AssignmentMode string

const (
	AssignmentModeAuto   AssignmentMode = "auto"
	AssignmentModeManual AssignmentMode = "manual"
)

func (mode AssignmentMode) IsValid() bool {
	return mode == AssignmentModeAuto || mode == AssignmentModeManual
}

type Responsible struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateResponsibleInput struct {
	Name string `json:"name"`
}

type Chamado struct {
	ID            int64           `json:"id"`
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	Priority      ChamadoPriority `json:"priority"`
	Status        ChamadoStatus   `json:"status"`
	ResponsibleID int64           `json:"responsible_id"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type CreateChamadoInput struct {
	Title          string          `json:"title"`
	Description    string          `json:"description"`
	Priority       ChamadoPriority `json:"priority"`
	Status         ChamadoStatus   `json:"status"`
	AssignmentMode AssignmentMode  `json:"assignment_mode"`
	ResponsibleID  *int64          `json:"responsible_id"`
}

type UpdateChamadoInput = CreateChamadoInput

type ChamadoFilters struct {
	Status        *ChamadoStatus
	Priority      *ChamadoPriority
	ResponsibleID *int64
	Search        string
}

type ChamadoStats struct {
	Total        int `json:"total"`
	Open         int `json:"open"`
	InProgress   int `json:"in_progress"`
	Resolved     int `json:"resolved"`
	HighPriority int `json:"high_priority"`
}
