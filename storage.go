package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func LoadProjects(path string) ([]Project, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Project{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []Project{}, nil
	}

	var projects []Project
	if err := json.Unmarshal(data, &projects); err != nil {
		return nil, err
	}
	for _, project := range projects {
		if err := ValidateProject(project); err != nil {
			return nil, fmt.Errorf("data proyek ID %d tidak valid: %w", project.ID, err)
		}
	}

	return projects, nil
}

func SaveProjects(path string, projects []Project) error {
	for _, project := range projects {
		if err := ValidateProject(project); err != nil {
			return fmt.Errorf("data proyek ID %d tidak valid: %w", project.ID, err)
		}
	}

	data, err := json.MarshalIndent(projects, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
