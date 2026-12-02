package cloakroom_test

import (
	"testing"

	"cloakroom"
)

func hang(t *testing.T, c *cloakroom.Cloakroom, item string) int {
	t.Helper()
	ticket, err := c.Hang(item)
	if err != nil {
		t.Fatal(err)
	}
	return ticket
}

func TestTicketsAreNumberedFromOne(t *testing.T) {
	c := cloakroom.New(10)
	first, second := hang(t, c, "green parka"), hang(t, c, "umbrella")
	if first != 1 || second != 2 {
		t.Errorf("tickets = %d, %d, want 1, 2", first, second)
	}
}

func TestRefusesItemsWhenEveryPegIsTaken(t *testing.T) {
	c := cloakroom.New(1)
	hang(t, c, "green parka")
	if _, err := c.Hang("umbrella"); err == nil {
		t.Error("Hang succeeded with no free pegs, want an error")
	}
}

func TestCollectingHandsBackTheItemOnThatTicket(t *testing.T) {
	c := cloakroom.New(10)
	hang(t, c, "green parka")
	ticket := hang(t, c, "umbrella")
	got, err := cloakroom.Collect(c, ticket)
	if err != nil || got != "umbrella" {
		t.Errorf("Collect = %q, %v, want umbrella, nil", got, err)
	}
}

func TestCollectingFreesThePeg(t *testing.T) {
	c := cloakroom.New(10)
	ticket := hang(t, c, "green parka")
	if _, err := cloakroom.Collect(c, ticket); err != nil {
		t.Fatal(err)
	}
	if got := c.FreePegs(); got != 10 {
		t.Errorf("FreePegs = %d, want 10", got)
	}
}

func TestRejectsATicketWithNothingOnItsPeg(t *testing.T) {
	c := cloakroom.New(10)
	if _, err := cloakroom.Collect(c, 7); err == nil {
		t.Error("Collect(7) succeeded, want an error")
	}
}

func TestAnItemCanOnlyBeCollectedOnce(t *testing.T) {
	c := cloakroom.New(10)
	ticket := hang(t, c, "green parka")
	if _, err := cloakroom.Collect(c, ticket); err != nil {
		t.Fatal(err)
	}
	if _, err := cloakroom.Collect(c, ticket); err == nil {
		t.Error("second Collect succeeded, want an error")
	}
}
