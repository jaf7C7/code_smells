package timetable_test

import (
	"testing"
	"time"

	timetable "exam_timetable"
)

var nineAM = time.Date(2026, time.May, 18, 9, 0, 0, 0, time.UTC)

func TestSittingEndsAfterTheLengthOfThePaper(t *testing.T) {
	sitting, err := timetable.Schedule("Maths", "Paper 2", "Hall B", "Mr Shah", nineAM, 90, 58, 60, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := nineAM.Add(90 * time.Minute); !sitting.End.Equal(want) {
		t.Errorf("End = %v, want %v", sitting.End, want)
	}
}

func TestCandidatesWithExtraTimeGetAQuarterAsLongAgain(t *testing.T) {
	sitting, err := timetable.Schedule("Maths", "Paper 2", "Hall B", "Mr Shah", nineAM, 120, 58, 60, 3)
	if err != nil {
		t.Fatal(err)
	}
	if want := nineAM.Add(150 * time.Minute); !sitting.ExtraTimeEnd.Equal(want) {
		t.Errorf("ExtraTimeEnd = %v, want %v", sitting.ExtraTimeEnd, want)
	}
}

func TestWithoutExtraTimeCandidatesEveryoneFinishesTogether(t *testing.T) {
	sitting, err := timetable.Schedule("Maths", "Paper 2", "Hall B", "Mr Shah", nineAM, 120, 58, 60, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !sitting.ExtraTimeEnd.Equal(sitting.End) {
		t.Errorf("ExtraTimeEnd = %v, want the same as End (%v)", sitting.ExtraTimeEnd, sitting.End)
	}
}

func TestAFullRoomIsAllowed(t *testing.T) {
	if _, err := timetable.Schedule("Maths", "Paper 2", "Hall B", "Mr Shah", nineAM, 90, 60, 60, 0); err != nil {
		t.Errorf("Schedule with 60 candidates in 60 seats = %v, want no error", err)
	}
}

func TestRefusesMoreCandidatesThanSeats(t *testing.T) {
	if _, err := timetable.Schedule("Maths", "Paper 2", "Hall B", "Mr Shah", nineAM, 90, 61, 60, 0); err == nil {
		t.Error("Schedule with 61 candidates in 60 seats succeeded, want an error")
	}
}

func TestRefusesMoreExtraTimeCandidatesThanCandidates(t *testing.T) {
	if _, err := timetable.Schedule("Maths", "Paper 2", "Hall B", "Mr Shah", nineAM, 90, 58, 60, 59); err == nil {
		t.Error("Schedule with 59 of 58 candidates on extra time succeeded, want an error")
	}
}

func TestNoticeDescribesTheSitting(t *testing.T) {
	sitting, err := timetable.Schedule("Maths", "Paper 2", "Hall B", "Mr Shah", nineAM, 90, 58, 60, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := "Maths Paper 2: Hall B, 09:00-10:30, invigilator Mr Shah"; sitting.Notice != want {
		t.Errorf("Notice = %q, want %q", sitting.Notice, want)
	}
}

func TestNoticeMentionsExtraTime(t *testing.T) {
	sitting, err := timetable.Schedule("Maths", "Paper 2", "Hall B", "Mr Shah", nineAM, 120, 58, 60, 3)
	if err != nil {
		t.Fatal(err)
	}
	if want := "Maths Paper 2: Hall B, 09:00-11:00, invigilator Mr Shah (extra time until 11:30)"; sitting.Notice != want {
		t.Errorf("Notice = %q, want %q", sitting.Notice, want)
	}
}
