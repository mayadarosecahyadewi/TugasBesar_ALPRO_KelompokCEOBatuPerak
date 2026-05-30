package main

import (
	"fmt"
	"strings"
	"time"
)

const (
	DateLayout       = "2006-01-02"
	StatusInProgress = "sedang dikerjakan"
	StatusDone       = "selesai"
	StatusPending    = "pending"
)

type Project struct {
	ID          int    `json:"id"`
	ProjectName string `json:"project_name"`
	ClientName  string `json:"client_name"`
	Deadline    string `json:"deadline"`
	Payment     int    `json:"payment"`
	Status      string `json:"status"`
}

func ValidStatuses() []string {
	return []string{StatusInProgress, StatusDone, StatusPending}
}

func IsValidStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case StatusInProgress, StatusDone, StatusPending:
		return true
	default:
		return false
	}
}

func NormalizeStatus(status string) (string, bool) {
	cleaned := strings.ToLower(strings.TrimSpace(status))
	switch cleaned {
	case "1", "sedang", "dikerjakan", StatusInProgress:
		return StatusInProgress, true
	case "2", StatusDone:
		return StatusDone, true
	case "3", StatusPending:
		return StatusPending, true
	default:
		return "", false
	}
}

func ValidateProject(project Project) error {
	if project.ID <= 0 {
		return fmt.Errorf("ID proyek harus lebih dari 0")
	}
	if strings.TrimSpace(project.ProjectName) == "" {
		return fmt.Errorf("nama proyek tidak boleh kosong")
	}
	if strings.TrimSpace(project.ClientName) == "" {
		return fmt.Errorf("nama klien tidak boleh kosong")
	}
	if _, err := time.Parse(DateLayout, project.Deadline); err != nil {
		return fmt.Errorf("deadline harus memakai format YYYY-MM-DD")
	}
	if project.Payment < 0 {
		return fmt.Errorf("bayaran tidak boleh negatif")
	}
	if !IsValidStatus(project.Status) {
		return fmt.Errorf("status harus salah satu dari: %s, %s, %s", StatusInProgress, StatusDone, StatusPending)
	}
	return nil
}

func NextProjectID(projects []Project) int {
	maxID := 0
	for _, project := range projects {
		if project.ID > maxID {
			maxID = project.ID
		}
	}
	return maxID + 1
}

func FindProjectIndexByID(projects []Project, id int) int {
	for i, project := range projects {
		if project.ID == id {
			return i
		}
	}
	return -1
}
