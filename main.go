package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	ics "github.com/arran4/golang-ical"
	"github.com/mstephenholl/go-solar"
)

func main() {
	const dateLayout = "2006-01-02"

	lat := flag.Float64("lat", 0.00, "Latitude value of position")
	lng := flag.Float64("lng", 0.00, "Longitude value of position")
	startArg := flag.String("start", time.Now().Format(dateLayout), "start date (YYYY-MM-DD)")
	flag.Parse()

	fmt.Printf("\nGot %v, %v\n", *lat, *lng)

	cal := ics.NewCalendar()
	cal.SetMethod(ics.MethodPublish)
	cal.SetXWRCalName("Daylight Calendar")

	loc := solar.NewLocation(*lat, *lng)

	// Generate events for one year
	start, err := time.Parse(dateLayout, *startArg)
	if err != nil {
		log.Fatalf("invalid --start: %v", err)
	}

	for i := range 365 {
		date := start.AddDate(0, 0, i)
		solarTime := solar.NewTimeFromDateTime(date)

		sunrise, sunset, err := solar.SunriseSunset(loc, solarTime)
		if err != nil && err != solar.ErrSunNeverRises && err != solar.ErrSunNeverSets {
			log.Printf("Error calculating sunrise/sunset for %v: %v", date, err)
			continue
		}
		dawn, dusk := solar.DawnDusk(loc, solarTime)

		elapsed := sunset.Sub(sunrise).Round(time.Second)

		// 1. First Light to Sunrise
		if !dawn.IsZero() && !sunrise.IsZero() {
			addEvent(cal, dawn, sunrise, "First Light", fmt.Sprintf("The period between dawn and sunrise. %s", elapsed.String()))
		}

		// 2. Sunset to Last Light
		if !sunset.IsZero() && !dusk.IsZero() {
			addEvent(cal, sunset, dusk, "Last Light", fmt.Sprintf("The period between sunset and dusk. %s", elapsed.String()))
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
