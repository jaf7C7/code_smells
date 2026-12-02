package seeds_test

import (
	"slices"
	"strings"
	"testing"

	seeds "seed_bank"
)

func stockedDrawer(t *testing.T) (*seeds.Drawer, *seeds.Ledger) {
	t.Helper()
	drawer, ledger := seeds.NewDrawer("A1", 10), &seeds.Ledger{}
	if err := ledger.Deposit(drawer, "runner bean", 4); err != nil {
		t.Fatal(err)
	}
	if err := ledger.Deposit(drawer, "kale", 3); err != nil {
		t.Fatal(err)
	}
	return drawer, ledger
}

func assertContents(t *testing.T, drawer *seeds.Drawer, want ...string) {
	t.Helper()
	if got := seeds.Contents(drawer); !slices.Equal(got, want) {
		t.Errorf("Contents = %q, want %q", got, want)
	}
}

func TestContentsListEachVarietyAlphabetically(t *testing.T) {
	drawer, _ := stockedDrawer(t)
	assertContents(t, drawer, "kale: 3", "runner bean: 4")
}

func TestDepositingAddsToWhatIsAlreadyThere(t *testing.T) {
	drawer, ledger := stockedDrawer(t)
	if err := ledger.Deposit(drawer, "kale", 2); err != nil {
		t.Fatal(err)
	}
	assertContents(t, drawer, "kale: 5", "runner bean: 4")
}

func TestADrawerCanBeFilledExactly(t *testing.T) {
	drawer, ledger := stockedDrawer(t)
	if err := ledger.Deposit(drawer, "leek", 3); err != nil {
		t.Errorf("Deposit(3 leek) = %v, want no error", err)
	}
}

func TestADrawerCannotBeOverfilled(t *testing.T) {
	drawer, ledger := stockedDrawer(t)
	err := ledger.Deposit(drawer, "leek", 4)
	if err == nil || !strings.Contains(err.Error(), "room for 3 more") {
		t.Errorf("Deposit(4 leek) = %v, want room for 3 more", err)
	}
}

func TestWithdrawingTakesPacketsOut(t *testing.T) {
	drawer, ledger := stockedDrawer(t)
	if err := ledger.Withdraw(drawer, "runner bean", 1); err != nil {
		t.Fatal(err)
	}
	assertContents(t, drawer, "kale: 3", "runner bean: 3")
}

func TestWithdrawingTheLastPacketRemovesTheVariety(t *testing.T) {
	drawer, ledger := stockedDrawer(t)
	if err := ledger.Withdraw(drawer, "kale", 3); err != nil {
		t.Fatal(err)
	}
	assertContents(t, drawer, "runner bean: 4")
}

func TestCannotWithdrawMoreThanTheDrawerHolds(t *testing.T) {
	drawer, ledger := stockedDrawer(t)
	err := ledger.Withdraw(drawer, "kale", 4)
	if err == nil || !strings.Contains(err.Error(), "only 3 kale") {
		t.Errorf("Withdraw(4 kale) = %v, want only 3 kale", err)
	}
}

func TestLedgerRecordsEveryMovement(t *testing.T) {
	drawer, ledger := stockedDrawer(t)
	if err := ledger.Withdraw(drawer, "kale", 1); err != nil {
		t.Fatal(err)
	}
	want := []string{"deposited 4 runner bean in A1", "deposited 3 kale in A1", "withdrew 1 kale from A1"}
	if got := ledger.Entries(); !slices.Equal(got, want) {
		t.Errorf("Entries = %q, want %q", got, want)
	}
}
