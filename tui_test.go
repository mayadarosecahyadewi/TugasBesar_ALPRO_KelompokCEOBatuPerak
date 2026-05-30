package main

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func press(model appModel, key tea.KeyType) appModel {
	updated, _ := model.Update(tea.KeyMsg{Type: key})
	return updated.(appModel)
}

func resize(model appModel, width, height int) appModel {
	updated, _ := model.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return updated.(appModel)
}

func typeText(model appModel, value string) appModel {
	for _, r := range value {
		updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		model = updated.(appModel)
	}
	return model
}

func manyProjects(count int) []Project {
	projects := make([]Project, 0, count)
	statuses := []string{StatusInProgress, StatusPending, StatusDone}
	for i := 1; i <= count; i++ {
		projects = append(projects, Project{
			ID:          i,
			ProjectName: "Project " + strconv.Itoa(i),
			ClientName:  "Client",
			Deadline:    "2026-06-20",
			Payment:     100000 * i,
			Status:      statuses[i%len(statuses)],
		})
	}
	return projects
}

func TestHomeNavigationOpensProjectListAndEscReturnsHome(t *testing.T) {
	model := NewAppModel(sampleProjects(), "")

	model = press(model, tea.KeyDown)
	model = press(model, tea.KeyEnter)
	if model.screen != screenProjectList {
		t.Fatalf("expected project list screen, got %v", model.screen)
	}
	if model.listTitle != "Semua Proyek" {
		t.Fatalf("expected all projects title, got %q", model.listTitle)
	}

	model = press(model, tea.KeyEsc)
	if model.screen != screenHome {
		t.Fatalf("expected home after esc, got %v", model.screen)
	}
}

func TestProjectListEnterOpensDetailAndEscReturnsList(t *testing.T) {
	model := NewAppModel(sampleProjects(), "")
	model = press(model, tea.KeyDown)
	model = press(model, tea.KeyEnter)

	model = press(model, tea.KeyEnter)
	if model.screen != screenProjectDetail {
		t.Fatalf("expected detail screen, got %v", model.screen)
	}
	if model.selectedProjectID != 1 {
		t.Fatalf("expected selected project ID 1, got %d", model.selectedProjectID)
	}

	model = press(model, tea.KeyEsc)
	if model.screen != screenProjectList {
		t.Fatalf("expected project list after esc, got %v", model.screen)
	}
}

func TestAddProjectFormCreatesProjectAndSavesJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects.json")
	model := NewAppModel(nil, path)

	model = press(model, tea.KeyEnter)
	model = typeText(model, "Landing Page")
	model = press(model, tea.KeyEnter)
	model = typeText(model, "Rani")
	model = press(model, tea.KeyEnter)
	model = typeText(model, "2026-06-20")
	model = press(model, tea.KeyEnter)
	model = typeText(model, "900000")
	model = press(model, tea.KeyEnter)
	model = press(model, tea.KeyEnter)

	if model.screen != screenProjectList {
		t.Fatalf("expected project list after submit, got %v", model.screen)
	}
	if len(model.projects) != 1 {
		t.Fatalf("expected 1 project, got %#v", model.projects)
	}
	if model.projects[0].ProjectName != "Landing Page" || model.projects[0].Status != StatusInProgress {
		t.Fatalf("unexpected project saved: %#v", model.projects[0])
	}

	loaded, err := LoadProjects(path)
	if err != nil {
		t.Fatalf("load saved projects failed: %v", err)
	}
	if len(loaded) != 1 || loaded[0].ProjectName != "Landing Page" {
		t.Fatalf("expected saved project in JSON, got %#v", loaded)
	}
}

func TestFormFiltersDeadlineAndPaymentInput(t *testing.T) {
	model := NewAppModel(nil, "")

	model = press(model, tea.KeyEnter)
	model = typeText(model, "Landing Page")
	model = press(model, tea.KeyEnter)
	model = typeText(model, "Rani")
	model = press(model, tea.KeyEnter)
	model = typeText(model, "abc20260620xyz")
	if model.formFields[2] != "2026-06-20" {
		t.Fatalf("expected filtered deadline 2026-06-20, got %q", model.formFields[2])
	}

	model = press(model, tea.KeyEnter)
	model = typeText(model, "9a0b0c000")
	if model.formFields[3] != "900000" {
		t.Fatalf("expected numeric-only payment 900000, got %q", model.formFields[3])
	}
}

func TestProjectListScrollsWithinTerminalHeight(t *testing.T) {
	model := NewAppModel(manyProjects(30), "")
	model = resize(model, 80, 12)
	model.homeCursor = menuIndexAllProjects
	model = press(model, tea.KeyEnter)

	for i := 0; i < 20; i++ {
		model = press(model, tea.KeyDown)
	}

	if model.listOffset == 0 {
		t.Fatalf("expected list offset to move after navigating past visible rows")
	}
}

func TestReportScrollsWithinTerminalHeight(t *testing.T) {
	model := NewAppModel(manyProjects(30), "")
	model = resize(model, 80, 10)
	model.homeCursor = menuIndexReport
	model = press(model, tea.KeyEnter)

	for i := 0; i < 4; i++ {
		model = press(model, tea.KeyDown)
	}

	if model.reportOffset == 0 {
		t.Fatalf("expected report offset to move after down navigation")
	}
}

func TestReportAndHomeRenderUseSameFrameHeightAfterBack(t *testing.T) {
	model := NewAppModel(manyProjects(30), "")
	model = resize(model, 100, 24)
	model.homeCursor = menuIndexReport
	model = press(model, tea.KeyEnter)
	reportLines := strings.Count(model.View(), "\n") + 1

	model = press(model, tea.KeyEsc)
	homeLines := strings.Count(model.View(), "\n") + 1

	if reportLines != homeLines {
		t.Fatalf("expected report and home to render the same frame height, got report=%d home=%d", reportLines, homeLines)
	}
}

func TestCompletedProjectDoesNotExposeStatusUpdateAction(t *testing.T) {
	model := NewAppModel(sampleProjects(), "")
	model.selectedProjectID = 2
	model.screen = screenProjectDetail

	view := model.View()
	if strings.Contains(view, "Update status") {
		t.Fatalf("completed project should not expose update status action, view:\n%s", view)
	}
}

func TestRupiahFormatUsesIndonesianThousandsSeparator(t *testing.T) {
	got := formatRupiah(5000000)
	if got != "Rp5.000.000" {
		t.Fatalf("expected Rp5.000.000, got %q", got)
	}
}

func TestSequentialSearchScreenFiltersLiveAndOpensDetail(t *testing.T) {
	model := NewAppModel(sampleProjects(), "")

	model.homeCursor = menuIndexSearchSequential
	model = press(model, tea.KeyEnter)
	model = typeText(model, "Bima")

	if model.screen != screenSearchInput {
		t.Fatalf("expected search screen, got %v", model.screen)
	}
	if model.listTitle != "Sequential Search" {
		t.Fatalf("expected sequential search title, got %q", model.listTitle)
	}
	if len(model.visibleProjects) != 2 {
		t.Fatalf("expected 2 search results, got %#v", model.visibleProjects)
	}

	model = press(model, tea.KeyEnter)
	if model.screen != screenProjectDetail {
		t.Fatalf("expected Enter to open selected project detail, got %v", model.screen)
	}
}
