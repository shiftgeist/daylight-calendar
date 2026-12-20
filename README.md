# Daylight Calendar

A Go tool to generate an iCalendar (.ics) file with daily solar events.

## Features

Generates three events per day for a full year:

1. **First Light**: From Dawn (Civil Twilight) to Sunrise.
2. **Daylight**: From Sunrise to Sunset.
3. **Last Light**: From Sunset to Dusk (Civil Twilight).

## Usage

```bash
go run main.go
```

Enter your coordinates when prompted (e.g., `50,9575809 6,8021572`). The tool will generate a `daylight.ics` file in the current directory.

## Installation

```bash
go mod tidy
go build -o daylight main.go
```
