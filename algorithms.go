package main

import "strings"

func cloneProjects(projects []Project) []Project {
	copied := make([]Project, len(projects))
	copy(copied, projects)
	return copied
}

func SequentialSearch(projects []Project, keyword string) []Project {
	cleanedKeyword := strings.ToLower(strings.TrimSpace(keyword))
	if cleanedKeyword == "" {
		return nil
	}

	var results []Project
	for _, project := range projects {
		projectName := strings.ToLower(project.ProjectName)
		clientName := strings.ToLower(project.ClientName)
		if strings.Contains(projectName, cleanedKeyword) || strings.Contains(clientName, cleanedKeyword) {
			results = append(results, project)
		}
	}
	return results
}

func BinarySearchByProjectName(projects []Project, projectName string) (Project, bool) {
	sorted := sortByProjectName(projects)
	target := strings.ToLower(strings.TrimSpace(projectName))
	left := 0
	right := len(sorted) - 1

	for left <= right {
		mid := (left + right) / 2
		current := strings.ToLower(sorted[mid].ProjectName)

		if current == target {
			return sorted[mid], true
		}
		if current < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return Project{}, false
}

func BinarySearchByClientName(projects []Project, clientName string) []Project {
	sorted := sortByClientName(projects)
	target := strings.ToLower(strings.TrimSpace(clientName))
	left := 0
	right := len(sorted) - 1
	foundIndex := -1

	for left <= right {
		mid := (left + right) / 2
		current := strings.ToLower(sorted[mid].ClientName)

		if current == target {
			foundIndex = mid
			break
		}
		if current < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	if foundIndex == -1 {
		return nil
	}

	start := foundIndex
	for start > 0 && strings.ToLower(sorted[start-1].ClientName) == target {
		start--
	}

	end := foundIndex
	for end < len(sorted)-1 && strings.ToLower(sorted[end+1].ClientName) == target {
		end++
	}

	return cloneProjects(sorted[start : end+1])
}

func sortByProjectName(projects []Project) []Project {
	sorted := cloneProjects(projects)

	for i := 1; i < len(sorted); i++ {
		key := sorted[i]
		j := i - 1
		for j >= 0 && strings.ToLower(sorted[j].ProjectName) > strings.ToLower(key.ProjectName) {
			sorted[j+1] = sorted[j]
			j--
		}
		sorted[j+1] = key
	}

	return sorted
}

func sortByClientName(projects []Project) []Project {
	sorted := cloneProjects(projects)

	for i := 1; i < len(sorted); i++ {
		key := sorted[i]
		j := i - 1
		for j >= 0 && strings.ToLower(sorted[j].ClientName) > strings.ToLower(key.ClientName) {
			sorted[j+1] = sorted[j]
			j--
		}
		sorted[j+1] = key
	}

	return sorted
}

func SelectionSortByDeadline(projects []Project) []Project {
	sorted := cloneProjects(projects)

	for i := 0; i < len(sorted)-1; i++ {
		minIndex := i
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Deadline < sorted[minIndex].Deadline {
				minIndex = j
			}
		}
		sorted[i], sorted[minIndex] = sorted[minIndex], sorted[i]
	}

	return sorted
}

func InsertionSortByPaymentDesc(projects []Project) []Project {
	sorted := cloneProjects(projects)

	for i := 1; i < len(sorted); i++ {
		key := sorted[i]
		j := i - 1
		for j >= 0 && sorted[j].Payment < key.Payment {
			sorted[j+1] = sorted[j]
			j--
		}
		sorted[j+1] = key
	}

	return sorted
}
