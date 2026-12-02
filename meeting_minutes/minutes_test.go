package minutes_test

import (
	"slices"
	"testing"

	minutes "meeting_minutes"
)

func meeting() minutes.Minutes {
	return minutes.Minutes{
		Committee: "Allotment Society",
		Held:      "3 March 2026",
		Items: []minutes.Item{
			{Topic: "Water butts", Discussion: "Two are leaking.", Action: "Priya to order replacements"},
			{Topic: "Seed swap", Discussion: "Agreed for April."},
		},
	}
}

func members() []minutes.Member {
	return []minutes.Member{
		{Email: "chair@example.com", Officer: true},
		{Email: "tom@example.com", ActionsOnly: true},
	}
}

const fullMinutes = "Minutes of the Allotment Society meeting, 3 March 2026\n" +
	"\n1. Water butts\nTwo are leaking.\nAction: Priya to order replacements\n" +
	"\n2. Seed swap\nAgreed for April.\n"

const actionsOnly = "Actions from the Allotment Society meeting, 3 March 2026\n" +
	"- Priya to order replacements\n"

func TestRendersTheFullMinutes(t *testing.T) {
	if got := minutes.Render(meeting(), false); got != fullMinutes {
		t.Errorf("Render =\n%s\nwant\n%s", got, fullMinutes)
	}
}

func TestRendersJustTheActions(t *testing.T) {
	if got := minutes.Render(meeting(), true); got != actionsOnly {
		t.Errorf("Render =\n%s\nwant\n%s", got, actionsOnly)
	}
}

func TestCirculatesToEveryMemberInTheFormTheyAskedFor(t *testing.T) {
	got := minutes.Circulate(meeting(), members(), false)
	want := []minutes.Email{
		{To: "chair@example.com", Subject: "Allotment Society minutes, 3 March 2026", Body: fullMinutes},
		{To: "tom@example.com", Subject: "Allotment Society minutes, 3 March 2026", Body: actionsOnly},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Circulate = %+v, want %+v", got, want)
	}
}

func TestDraftGoesOnlyToOfficers(t *testing.T) {
	got := minutes.Circulate(meeting(), members(), true)
	want := []minutes.Email{
		{To: "chair@example.com", Subject: "DRAFT: Allotment Society minutes, 3 March 2026", Body: fullMinutes},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Circulate = %+v, want %+v", got, want)
	}
}
