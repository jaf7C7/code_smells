package hall

import "fmt"

type Repair struct {
	Job        string
	ReportedBy string
	Done       bool
}

func (h *Hall) ReportRepair(job, reportedBy string) int {
	h.repairs = append(h.repairs, Repair{Job: job, ReportedBy: reportedBy})
	return len(h.repairs)
}

func (h *Hall) MarkRepaired(ticket int) error {
	if ticket < 1 || ticket > len(h.repairs) {
		return fmt.Errorf("no repair ticket %d", ticket)
	}
	h.repairs[ticket-1].Done = true
	return nil
}

func (h *Hall) OutstandingRepairs() []string {
	var jobs []string
	for _, r := range h.repairs {
		if !r.Done {
			jobs = append(jobs, r.Job)
		}
	}
	return jobs
}
