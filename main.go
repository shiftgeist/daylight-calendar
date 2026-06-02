package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
	"github.com/mstephenholl/go-solar"
)

func main() {
	var input string
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter coordinates (lat lng): ")
	input, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}

	parts := strings.Fields(strings.TrimSpace(strings.ReplaceAll(input, ",", ".")))
	if len(parts) != 2 {
		log.Fatal("Invalid input. Please enter as 'lat lng'")
	}

	lat, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		log.Fatal("Invalid latitude:", err)
	}
	lng, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		log.Fatal("Invalid longitude:", err)
	}

	fmt.Printf("\nGot %v, %v\n", lat, lng)

	cal := ics.NewCalendar()
	cal.SetMethod(ics.MethodPublish)
	cal.SetXWRCalName("Daylight Calendar")

	loc := solar.NewLocation(lat, lng)
	now := time.Now()

	// Generate events for one year
	start := time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
	for i := range 365 {
		date := start.AddDate(0, 0, i)
		solarTime := solar.NewTimeFromDateTime(date)

		sunrise, sunset, err := solar.SunriseSunset(loc, solarTime)
		if err != nil && err != solar.ErrSunNeverRises && err != solar.ErrSunNeverSets {
			log.Printf("Error calculating sunrise/sunset for %v: %v", date, err)
			continue
		}
		dawn, dusk := solar.DawnDusk(loc, solarTime)

		// 1. First Light to Sunrise
		if !dawn.IsZero() && !sunrise.IsZero() {
			addEvent(cal, dawn, sunrise, "First Light", "The period between dawn and sunrise.")
		}

		// 2. Sunrise to Sunset
		// if !sunrise.IsZero() && !sunset.IsZero() {
		// 	addEvent(cal, sunrise, sunset, "Daylight", "The period between sunrise and sunset.")
		// }

		// 3. Sunset to Last Light
		if !sunset.IsZero() && !dusk.IsZero() {
			addEvent(cal, sunset, dusk, "Last Light", "The period between sunset and dusk.")
		}
	}

	fmt.Printf("Created %v events\n", len(cal.Events()))

	f, err := os.Create("daylight.ics")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	if err := cal.SerializeTo(f); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Calendar generated: daylight.ics")
}

func addEvent(cal *ics.Calendar, start, end time.Time, summary, description string) {
	if start.IsZero() || end.IsZero() || end.Before(start) {
		return
	}

	event := cal.AddEvent(fmt.Sprintf("%d-%s@daylight-calendar", start.Unix(), summary))
	event.SetCreatedTime(time.Now())
	event.SetDtStampTime(time.Now())
	event.SetModifiedAt(time.Now())
	event.SetStartAt(start)
	event.SetEndAt(end)
	event.SetSummary(summary)
	event.SetDescription(description)
}
