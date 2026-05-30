package main

type ReportSummary struct {
	Completed             []Project
	Active                []Project
	TotalCompletedPayment int
	TotalActivePayment    int
	TotalPayment          int
}

func BuildReport(projects []Project) ReportSummary {
	var report ReportSummary

	for _, project := range projects {
		if project.Status == StatusDone {
			report.Completed = append(report.Completed, project)
			report.TotalCompletedPayment += project.Payment
		} else {
			report.Active = append(report.Active, project)
			report.TotalActivePayment += project.Payment
		}
		report.TotalPayment += project.Payment
	}

	return report
}
