package hives_test

import (
	"slices"
	"testing"

	hives "beehives"
)

func hive(t *testing.T, name string, supers, cappedFrames int) hives.Hive {
	t.Helper()
	h, err := hives.NewHive(name, supers, cappedFrames)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestRejectsMoreCappedFramesThanTheSupersHold(t *testing.T) {
	if _, err := hives.NewHive("Meadow", 1, 11); err == nil {
		t.Error("NewHive(1 super, 11 frames) succeeded, want an error")
	}
}

func TestRejectsANegativeFrameCount(t *testing.T) {
	if _, err := hives.NewHive("Meadow", 1, -1); err == nil {
		t.Error("NewHive(-1 frames) succeeded, want an error")
	}
}

func TestEachCappedFrameHoldsTwoAndAHalfKilos(t *testing.T) {
	if got := hives.HoneyKg(hive(t, "Meadow", 1, 4)); got != 10 {
		t.Errorf("HoneyKg = %v, want 10", got)
	}
}

func TestAHiveWithNoSupersNeedsOne(t *testing.T) {
	if got := hives.Status(hive(t, "Meadow", 0, 0)); got != "add a super" {
		t.Errorf("Status = %q, want add a super", got)
	}
}

func TestAHiveIsReadyToHarvestWhenEightyPercentCapped(t *testing.T) {
	if got := hives.Status(hive(t, "Meadow", 2, 16)); got != "ready to harvest" {
		t.Errorf("16 of 20 frames: Status = %q, want ready to harvest", got)
	}
	if got := hives.Status(hive(t, "Meadow", 2, 15)); got == "ready to harvest" {
		t.Errorf("15 of 20 frames: Status = %q, want not ready", got)
	}
}

func TestAHiveHalfCappedNeedsAnotherSuper(t *testing.T) {
	if got := hives.Status(hive(t, "Meadow", 2, 10)); got != "add a super" {
		t.Errorf("10 of 20 frames: Status = %q, want add a super", got)
	}
}

func TestAHiveLessThanHalfCappedIsBuildingUp(t *testing.T) {
	if got := hives.Status(hive(t, "Meadow", 2, 9)); got != "building up" {
		t.Errorf("9 of 20 frames: Status = %q, want building up", got)
	}
}

func TestHarvestTakesHoneyOnlyFromReadyHives(t *testing.T) {
	apiary := []hives.Hive{
		hive(t, "Meadow", 1, 8),
		hive(t, "Orchard", 1, 3),
		hive(t, "Hedge", 2, 20),
	}
	kg, ready := hives.Harvest(apiary)
	if kg != 70 || !slices.Equal(ready, []string{"Meadow", "Hedge"}) {
		t.Errorf("Harvest = %v kg from %v, want 70 kg from [Meadow Hedge]", kg, ready)
	}
}
