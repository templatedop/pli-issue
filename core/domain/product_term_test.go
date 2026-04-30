package domain

import (
	"testing"
	"time"
)

func TestResolveAEAWithdrawalDates15Year(t *testing.T) {
	commencementDate := time.Date(2026, time.March, 26, 0, 0, 0, 0, time.UTC)

	first, second, third, err := ResolveAEAWithdrawalDates(15, commencementDate)
	if err != nil {
		t.Fatalf("ResolveAEAWithdrawalDates returned error: %v", err)
	}

	if got, want := first.Format("2006-01-02"), "2032-03-26"; got != want {
		t.Fatalf("first withdrawal date = %s, want %s", got, want)
	}
	if got, want := second.Format("2006-01-02"), "2035-03-26"; got != want {
		t.Fatalf("second withdrawal date = %s, want %s", got, want)
	}
	if got, want := third.Format("2006-01-02"), "2038-03-26"; got != want {
		t.Fatalf("third withdrawal date = %s, want %s", got, want)
	}
}

func TestResolveAEAWithdrawalDates20Year(t *testing.T) {
	commencementDate := time.Date(2026, time.March, 26, 0, 0, 0, 0, time.UTC)

	first, second, third, err := ResolveAEAWithdrawalDates(20, commencementDate)
	if err != nil {
		t.Fatalf("ResolveAEAWithdrawalDates returned error: %v", err)
	}

	if got, want := first.Format("2006-01-02"), "2034-03-26"; got != want {
		t.Fatalf("first withdrawal date = %s, want %s", got, want)
	}
	if got, want := second.Format("2006-01-02"), "2038-03-26"; got != want {
		t.Fatalf("second withdrawal date = %s, want %s", got, want)
	}
	if got, want := third.Format("2006-01-02"), "2042-03-26"; got != want {
		t.Fatalf("third withdrawal date = %s, want %s", got, want)
	}
}
