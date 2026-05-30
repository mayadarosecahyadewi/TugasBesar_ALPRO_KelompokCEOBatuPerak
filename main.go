package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

const storagePath = "projects.json"

func main() {
	projects, err := LoadProjects(storagePath)
	if err != nil {
		fmt.Printf("Gagal memuat data: %v\n", err)
		os.Exit(1)
	}

	program := tea.NewProgram(NewAppModel(projects, storagePath), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Printf("Aplikasi berhenti karena error: %v\n", err)
		os.Exit(1)
	}
}
