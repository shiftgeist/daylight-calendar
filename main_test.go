package main

import (
	"testing"
	"time"

	ics "github.com/arran4/golang-ical"
)

func TestAddEvent(t *testing.T) {
	cal := ics.NewCalendar()
	start := time.Date(2026, 10, 10, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 10, 10, 11, 0, 0, 0, time.UTC)
	summary := "Test Event"
	description := "Test Description"

	addEvent(cal, start, end, summary, description)

	events := cal.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	event := events[0]
	if event.GetProperty(ics.ComponentPropertySummary).Value != summary {
		t.Errorf("expected summary %q, got %q", summary, event.GetProperty(ics.ComponentPropertySummary).Value)
	}
}

func TestAddEventInvalidTimes(t *testing.T) {
	cal := ics.NewCalendar()
	start := time.Date(2026, 10, 10, 11, 0, 0, 0, time.UTC)
	end := time.Date(2026, 10, 10, 10, 0, 0, 0, time.UTC) // end before start

	addEvent(cal, start, end, "Invalid", "Should not be added")

	if len(cal.Events()) != 0 {
		t.Errorf("expected 0 events, got %d", len(cal.Events()))
	}
}
