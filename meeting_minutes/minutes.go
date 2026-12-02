package minutes

import (
	"fmt"
	"strings"
)

type Item struct {
	Topic      string
	Discussion string
	Action     string
}

type Minutes struct {
	Committee string
	Held      string
	Items     []Item
}

type Member struct {
	Email       string
	Officer     bool
	ActionsOnly bool
}

type Email struct {
	To      string
	Subject string
	Body    string
}

func Render(m Minutes, actionsOnly bool) string {
	var b strings.Builder
	if actionsOnly {
		fmt.Fprintf(&b, "Actions from the %s meeting, %s\n", m.Committee, m.Held)
		for _, item := range m.Items {
			if item.Action != "" {
				fmt.Fprintf(&b, "- %s\n", item.Action)
			}
		}
		return b.String()
	}
	fmt.Fprintf(&b, "Minutes of the %s meeting, %s\n", m.Committee, m.Held)
	for i, item := range m.Items {
		fmt.Fprintf(&b, "\n%d. %s\n%s\n", i+1, item.Topic, item.Discussion)
		if item.Action != "" {
			fmt.Fprintf(&b, "Action: %s\n", item.Action)
		}
	}
	return b.String()
}

func Circulate(m Minutes, members []Member, draft bool) []Email {
	subject := fmt.Sprintf("%s minutes, %s", m.Committee, m.Held)
	recipients := members
	if draft {
		subject = "DRAFT: " + subject
		recipients = nil
		for _, member := range members {
			if member.Officer {
				recipients = append(recipients, member)
			}
		}
	}
	var emails []Email
	for _, member := range recipients {
		emails = append(emails, Email{To: member.Email, Subject: subject, Body: Render(m, member.ActionsOnly)})
	}
	return emails
}
