package mcp

import (
	"time"

	mcpkit "github.com/FacileStudio/tronc/mcp"
	"github.com/momoirodouhu/Agenda/apps/api/modules/events"
)

// Description limits of the two read formats.
const (
	conciseDescription  = 300
	detailedDescription = 20_000
)

// eventZone is the zone an event is anchored in, or fallback.
func eventZone(e events.EventResponse, fallback *time.Location) *time.Location {
	if e.Timezone == "" {
		return fallback
	}
	if loc, err := time.LoadLocation(e.Timezone); err == nil {
		return loc
	}
	return fallback
}

// when renders an event bound: a UTC date for an all-day event, else RFC 3339
// in loc.
func when(t time.Time, allDay bool, loc *time.Location) string {
	if allDay {
		return t.UTC().Format(dateLayout)
	}
	return stamp(t, loc)
}

// allDayEndDate returns the inclusive last date string of an all-day event
// whose EndAt is stored as an exclusive UTC midnight date.
func allDayEndDate(start, end time.Time) string {
	eu := end.UTC()
	if eu.Hour() == 0 && eu.Minute() == 0 && eu.Second() == 0 && eu.Nanosecond() == 0 && eu.After(start.UTC()) {
		eu = eu.AddDate(0, 0, -1)
	}
	return eu.Format(dateLayout)
}

// summarize renders one event of a list in loc.
func summarize(e events.EventResponse, loc *time.Location, full bool) eventSummary {
	end := when(e.EndAt, e.IsAllDay, loc)
	if e.IsAllDay {
		end = allDayEndDate(e.StartAt, e.EndAt)
	}
	s := eventSummary{
		EventID: e.ID, CalendarID: e.CalendarID, Title: e.Title, AllDay: e.IsAllDay, Location: e.Location,
		Start: when(e.StartAt, e.IsAllDay, loc), End: end,
	}
	if e.OccurrenceStart != nil && e.RecurrenceRule != "" {
		s.OccurrenceStart = stamp(*e.OccurrenceStart, loc)
	}
	if full {
		description, _ := mcpkit.Clip(e.Description, conciseDescription)
		s.eventDetail = eventDetail{
			Description: description, Status: e.Status, Timezone: e.Timezone, RecurrenceRule: e.RecurrenceRule,
			ConferenceURL: e.ConferenceURL, Attendees: attendeeEmails(e.Attendees),
		}
	}
	return s
}

// attendeeEmails lists the invitees' addresses.
func attendeeEmails(list []events.Attendee) []string {
	emails := make([]string, 0, len(list))
	for _, a := range list {
		emails = append(emails, a.Email)
	}
	return emails
}

// fullEvent renders one event with everything a model may need.
func fullEvent(e events.EventResponse) eventOutput {
	loc := eventZone(e, time.UTC)
	description, cut := mcpkit.Clip(e.Description, detailedDescription)
	end := when(e.EndAt, e.IsAllDay, loc)
	if e.IsAllDay {
		end = allDayEndDate(e.StartAt, e.EndAt)
	}
	out := eventOutput{
		EventID: e.ID, CalendarID: e.CalendarID, Title: e.Title, AllDay: e.IsAllDay, Timezone: loc.String(),
		Start: when(e.StartAt, e.IsAllDay, loc), End: end, Status: e.Status,
		Location: e.Location, Description: description, Truncated: cut, RecurrenceRule: e.RecurrenceRule,
		ConferenceURL: e.ConferenceURL, Exceptions: len(e.Exceptions),
	}
	for _, a := range e.Attendees {
		out.Attendees = append(out.Attendees, attendee{Email: a.Email, Name: a.Name, Response: a.Response})
	}
	for _, r := range e.Reminders {
		out.Reminders = append(out.Reminders, r.MinutesBefore)
	}
	return out
}
