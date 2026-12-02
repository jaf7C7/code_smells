package club_test

import (
	"slices"
	"testing"
	"time"

	club "running_club"
)

func day(year int, month time.Month, d int) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
}

var parkrun = club.Race{Name: "Parkrun", Km: 5, Time: 25 * time.Minute}

func TestRenewingEarlyExtendsFromTheCurrentExpiry(t *testing.T) {
	m := club.Member{Name: "Priya", PaidUntil: day(2026, 3, 31)}
	club.Renew(&m, day(2026, 3, 1))
	if want := day(2027, 3, 31); !m.PaidUntil.Equal(want) {
		t.Errorf("PaidUntil = %v, want %v", m.PaidUntil, want)
	}
}

func TestRenewingAfterLapsingStartsFromToday(t *testing.T) {
	m := club.Member{Name: "Priya", PaidUntil: day(2025, 3, 31)}
	club.Renew(&m, day(2026, 6, 1))
	if want := day(2027, 6, 1); !m.PaidUntil.Equal(want) {
		t.Errorf("PaidUntil = %v, want %v", m.PaidUntil, want)
	}
}

func TestListsMembersWhoseSubscriptionHasRunOut(t *testing.T) {
	members := []club.Member{
		{Name: "Priya", PaidUntil: day(2026, 5, 31)},
		{Name: "Tom", PaidUntil: day(2026, 6, 1)},
		{Name: "Una", PaidUntil: day(2027, 1, 1)},
	}
	got := club.Lapsed(members, day(2026, 6, 1))
	if want := []string{"Priya"}; !slices.Equal(got, want) {
		t.Errorf("Lapsed = %v, want %v", got, want)
	}
}

func TestMembersBecomeVeteransTenYearsAfterJoining(t *testing.T) {
	m := club.Member{Name: "Priya", Joined: day(2016, 6, 1)}
	if club.IsVeteran(m, day(2026, 5, 31)) {
		t.Error("IsVeteran the day before ten years = true, want false")
	}
	if !club.IsVeteran(m, day(2026, 6, 1)) {
		t.Error("IsVeteran on the tenth anniversary = false, want true")
	}
}

func TestPaidUpMembersCanEnterRaces(t *testing.T) {
	m := club.Member{Name: "Tom", PaidUntil: day(2026, 6, 1)}
	if err := club.Enter(&m, parkrun, day(2026, 6, 1)); err != nil {
		t.Fatalf("Enter = %v, want no error", err)
	}
	if want := []club.Race{parkrun}; !slices.Equal(m.Races, want) {
		t.Errorf("Races = %v, want %v", m.Races, want)
	}
}

func TestLapsedMembersCannotEnterRaces(t *testing.T) {
	m := club.Member{Name: "Priya", PaidUntil: day(2026, 5, 31)}
	if err := club.Enter(&m, parkrun, day(2026, 6, 1)); err == nil {
		t.Error("Enter succeeded for a lapsed member, want an error")
	}
	if len(m.Races) != 0 {
		t.Errorf("Races = %v, want none", m.Races)
	}
}

func TestBestPaceIsTheFastestTimePerKilometre(t *testing.T) {
	m := club.Member{Name: "Una", Races: []club.Race{
		{Name: "10K", Km: 10, Time: 55 * time.Minute},
		parkrun,
		{Name: "Half", Km: 21.1, Time: 2 * time.Hour},
	}}
	got, ok := club.BestPace(m)
	if want := 5 * time.Minute; !ok || got != want {
		t.Errorf("BestPace = %v, %v, want %v, true", got, ok, want)
	}
}

func TestNoBestPaceWithoutAnyRaces(t *testing.T) {
	if _, ok := club.BestPace(club.Member{Name: "Una"}); ok {
		t.Error("BestPace reported a pace for a member with no races")
	}
}
