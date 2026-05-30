package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

func sampleProjects() []Project {
	return []Project{
		{ID: 1, ProjectName: "Website Toko", ClientName: "Bima", Deadline: "2026-06-12", Payment: 2500000, Status: StatusInProgress},
		{ID: 2, ProjectName: "Logo Cafe", ClientName: "Ani", Deadline: "2026-05-29", Payment: 700000, Status: StatusDone},
		{ID: 3, ProjectName: "Dashboard UMKM", ClientName: "Citra", Deadline: "2026-06-01", Payment: 4200000, Status: StatusPending},
		{ID: 4, ProjectName: "Aplikasi Kasir", ClientName: "Bima", Deadline: "2026-05-25", Payment: 3500000, Status: StatusInProgress},
	}
}

func TestValidateProjectRejectsInvalidInput(t *testing.T) {
	valid := Project{
		ID:          1,
		ProjectName: "Website Toko",
		ClientName:  "Bima",
		Deadline:    "2026-06-12",
		Payment:     2500000,
		Status:      StatusInProgress,
	}

	if err := ValidateProject(valid); err != nil {
		t.Fatalf("expected valid project, got error: %v", err)
	}

	tests := []struct {
		name    string
		project Project
	}{
		{name: "empty project name", project: Project{ID: 1, ClientName: "Bima", Deadline: "2026-06-12", Payment: 1, Status: StatusInProgress}},
		{name: "empty client name", project: Project{ID: 1, ProjectName: "Website", Deadline: "2026-06-12", Payment: 1, Status: StatusInProgress}},
		{name: "bad deadline", project: Project{ID: 1, ProjectName: "Website", ClientName: "Bima", Deadline: "12-06-2026", Payment: 1, Status: StatusInProgress}},
		{name: "negative payment", project: Project{ID: 1, ProjectName: "Website", ClientName: "Bima", Deadline: "2026-06-12", Payment: -1, Status: StatusInProgress}},
		{name: "bad status", project: Project{ID: 1, ProjectName: "Website", ClientName: "Bima", Deadline: "2026-06-12", Payment: 1, Status: "mulai"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateProject(tt.project); err == nil {
				t.Fatalf("expected validation error")
			}
		})
	}
}

func TestNextProjectIDUsesLargestExistingID(t *testing.T) {
	projects := []Project{
		{ID: 3},
		{ID: 9},
		{ID: 4},
	}

	got := NextProjectID(projects)
	if got != 10 {
		t.Fatalf("expected next ID 10, got %d", got)
	}

	if got := NextProjectID(nil); got != 1 {
		t.Fatalf("expected first ID 1, got %d", got)
	}
}

func TestSequentialSearchFindsProjectOrClientCaseInsensitive(t *testing.T) {
	projects := sampleProjects()

	got := SequentialSearch(projects, "bima")
	if len(got) != 2 {
		t.Fatalf("expected 2 projects for Bima, got %d", len(got))
	}

	got = SequentialSearch(projects, "logo")
	if len(got) != 1 || got[0].ProjectName != "Logo Cafe" {
		t.Fatalf("expected Logo Cafe result, got %#v", got)
	}
}

func TestBinarySearchByProjectNameFindsExactNameWithoutMutatingInput(t *testing.T) {
	projects := sampleProjects()
	original := append([]Project(nil), projects...)

	got, found := BinarySearchByProjectName(projects, "dashboard umkm")
	if !found {
		t.Fatalf("expected project to be found")
	}
	if got.ID != 3 {
		t.Fatalf("expected Dashboard UMKM ID 3, got %#v", got)
	}
	if !reflect.DeepEqual(projects, original) {
		t.Fatalf("binary search should not mutate input")
	}

	_, found = BinarySearchByProjectName(projects, "Tidak Ada")
	if found {
		t.Fatalf("expected missing project to not be found")
	}
}

func TestBinarySearchByClientNameFindsAllMatchingClientsWithoutMutatingInput(t *testing.T) {
	projects := sampleProjects()
	original := append([]Project(nil), projects...)

	got := BinarySearchByClientName(projects, "bima")
	if len(got) != 2 {
		t.Fatalf("expected 2 projects for Bima, got %#v", got)
	}
	if got[0].ClientName != "Bima" || got[1].ClientName != "Bima" {
		t.Fatalf("expected only Bima projects, got %#v", got)
	}
	if !reflect.DeepEqual(projects, original) {
		t.Fatalf("binary search should not mutate input")
	}

	got = BinarySearchByClientName(projects, "Tidak Ada")
	if len(got) != 0 {
		t.Fatalf("expected no projects for missing client, got %#v", got)
	}
}

func TestSelectionSortByDeadlineReturnsAscendingCopy(t *testing.T) {
	projects := sampleProjects()
	original := append([]Project(nil), projects...)

	got := SelectionSortByDeadline(projects)
	wantIDs := []int{4, 2, 3, 1}
	for i, wantID := range wantIDs {
		if got[i].ID != wantID {
			t.Fatalf("at index %d expected ID %d, got %d", i, wantID, got[i].ID)
		}
	}
	if !reflect.DeepEqual(projects, original) {
		t.Fatalf("selection sort should not mutate input")
	}
}

func TestInsertionSortByPaymentDescReturnsDescendingCopy(t *testing.T) {
	projects := sampleProjects()
	original := append([]Project(nil), projects...)

	got := InsertionSortByPaymentDesc(projects)
	wantIDs := []int{3, 4, 1, 2}
	for i, wantID := range wantIDs {
		if got[i].ID != wantID {
			t.Fatalf("at index %d expected ID %d, got %d", i, wantID, got[i].ID)
		}
	}
	if !reflect.DeepEqual(projects, original) {
		t.Fatalf("insertion sort should not mutate input")
	}
}

func TestSaveAndLoadProjectsJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects.json")
	projects := sampleProjects()

	if err := SaveProjects(path, projects); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	got, err := LoadProjects(path)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if !reflect.DeepEqual(got, projects) {
		t.Fatalf("loaded projects mismatch\nwant: %#v\ngot:  %#v", projects, got)
	}
}

func TestLoadProjectsReturnsEmptyForMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")

	got, err := LoadProjects(path)
	if err != nil {
		t.Fatalf("expected missing file to load as empty, got error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty projects, got %#v", got)
	}
}

func TestBuildReportGroupsProjectsAndTotalsPayment(t *testing.T) {
	report := BuildReport(sampleProjects())

	if len(report.Completed) != 1 || report.Completed[0].ID != 2 {
		t.Fatalf("expected one completed project with ID 2, got %#v", report.Completed)
	}
	if len(report.Active) != 3 {
		t.Fatalf("expected three active projects, got %#v", report.Active)
	}
	if report.TotalCompletedPayment != 700000 {
		t.Fatalf("expected completed total 700000, got %d", report.TotalCompletedPayment)
	}
	if report.TotalActivePayment != 10200000 {
		t.Fatalf("expected active total 10200000, got %d", report.TotalActivePayment)
	}
	if report.TotalPayment != 10900000 {
		t.Fatalf("expected total 10900000, got %d", report.TotalPayment)
	}
}
