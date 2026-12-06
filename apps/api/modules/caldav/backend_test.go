package caldav

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/momoirodouhu/Agenda/apps/api/schemas"

	gocaldav "github.com/emersion/go-webdav/caldav"
)

// Apple's MKCALENDAR body uses namespaced elements; confirm displayname and
// color are extracted and the #RRGGBBAA color is trimmed to #RRGGBB.
func TestMkcalendarBodyParse(t *testing.T) {
	body := `<?xml version="1.0" encoding="utf-8"?>
<B:mkcalendar xmlns:B="urn:ietf:params:xml:ns:caldav">
  <A:set xmlns:A="DAV:">
    <A:prop>
      <A:displayname>Personal</A:displayname>
      <D:calendar-color xmlns:D="http://apple.com/ns/ical/">#1D9BF6FF</D:calendar-color>
    </A:prop>
  </A:set>
</B:mkcalendar>`
	var m mkcalendarBody
	if err := xml.Unmarshal([]byte(body), &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if m.DisplayName != "Personal" {
		t.Fatalf("displayname = %q, want Personal", m.DisplayName)
	}
	if got := normalizeColor(m.Color); got != "#1D9BF6" {
		t.Fatalf("normalizeColor = %q, want #1D9BF6", got)
	}
}

// macOS Reminders (remindd) creates a VTODO-only collection via MKCALENDAR;
// Agenda is events-only, so such a request must be detected and rejected.
func TestMkcalendarTasksOnlyDetection(t *testing.T) {
	tasks := `<?xml version="1.0" encoding="utf-8"?>
<B:mkcalendar xmlns:B="urn:ietf:params:xml:ns:caldav">
  <A:set xmlns:A="DAV:">
    <A:prop>
      <A:displayname>DEFAULT_TASK_CALENDAR_NAME</A:displayname>
      <B:supported-calendar-component-set>
        <B:comp name="VTODO"/>
      </B:supported-calendar-component-set>
    </A:prop>
  </A:set>
</B:mkcalendar>`
	var tm mkcalendarBody
	if err := xml.Unmarshal([]byte(tasks), &tm); err != nil {
		t.Fatalf("unmarshal tasks: %v", err)
	}
	if !tm.isTasksOnly() {
		t.Fatalf("VTODO-only collection must be rejected, isTasksOnly=false")
	}

	events := `<?xml version="1.0" encoding="utf-8"?>
<B:mkcalendar xmlns:B="urn:ietf:params:xml:ns:caldav">
  <A:set xmlns:A="DAV:">
    <A:prop>
      <A:displayname>Work</A:displayname>
      <B:supported-calendar-component-set>
        <B:comp name="VEVENT"/>
      </B:supported-calendar-component-set>
    </A:prop>
  </A:set>
</B:mkcalendar>`
	var em mkcalendarBody
	if err := xml.Unmarshal([]byte(events), &em); err != nil {
		t.Fatalf("unmarshal events: %v", err)
	}
	if em.isTasksOnly() {
		t.Fatalf("VEVENT collection must be allowed, isTasksOnly=true")
	}

	var none mkcalendarBody
	if none.isTasksOnly() {
		t.Fatalf("empty component set must be allowed, isTasksOnly=true")
	}
}

// A single event with empty or corrupt raw_ics must not fail the CalDAV read;
// otherwise one bad row breaks the entire calendar's sync.
func TestToCalendarObjectFallback(t *testing.T) {
	start := time.Date(2026, 6, 25, 10, 0, 0, 0, time.UTC)
	cases := map[string]string{
		"empty":   "",
		"corrupt": "not a calendar",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			e := &schemas.Event{
				UID:     "u-" + name,
				Title:   "Rebuilt",
				StartAt: start,
				EndAt:   start.Add(time.Hour),
				Status:  "confirmed",
				Color:   "#2563eb",
				RawICS:  raw,
			}
			co, err := toCalendarObject(e, "/dav/x/calendars/1/"+e.UID+".ics")
			if err != nil {
				t.Fatalf("expected fallback, got error: %v", err)
			}
			evts := co.Data.Events()
			if len(evts) != 1 {
				t.Fatalf("expected 1 rebuilt VEVENT, got %d", len(evts))
			}
			if uid, _ := evts[0].Props.Text("UID"); uid != e.UID {
				t.Fatalf("rebuilt UID = %q, want %q", uid, e.UID)
			}
			if color, _ := evts[0].Props.Text("COLOR"); color != e.Color {
				t.Fatalf("rebuilt COLOR = %q, want %q", color, e.Color)
			}
		})
	}
}

type stubCaldavBackend struct {
	gocaldav.Backend
	cal          gocaldav.Calendar
	updatedColor string
}

func (s *stubCaldavBackend) CurrentUserPrincipal(context.Context) (string, error) {
	return "/dav/alice@example.com", nil
}

func (s *stubCaldavBackend) CalendarHomeSetPath(context.Context) (string, error) {
	return "/dav/alice@example.com/calendars", nil
}

func (s *stubCaldavBackend) GetCalendar(context.Context, string) (*gocaldav.Calendar, error) {
	c := s.cal
	return &c, nil
}

func (s *stubCaldavBackend) UpdateCalendarColor(_ context.Context, _ string, color string) error {
	s.updatedColor = color
	s.cal.Color = normalizeColor(color)
	return nil
}

func TestPropPatchCalendarColor(t *testing.T) {
	stub := &stubCaldavBackend{
		cal: gocaldav.Calendar{
			Path:  "/dav/alice@example.com/calendars/1",
			Name:  "Work",
			Color: "#1D9BF6",
		},
	}
	h := &gocaldav.Handler{Backend: stub, Prefix: davPrefix}

	body := `<?xml version="1.0" encoding="utf-8"?>
<d:propertyupdate xmlns:d="DAV:" xmlns:a="http://apple.com/ns/ical/">
  <d:set><d:prop><a:calendar-color>#FF0000FF</a:calendar-color><d:displayname>Renamed</d:displayname></d:prop></d:set>
</d:propertyupdate>`

	req := httptest.NewRequest("PROPPATCH", stub.cal.Path+"/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/xml")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusMultiStatus {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusMultiStatus, rec.Body.String())
	}
	respBody := rec.Body.String()
	if !strings.Contains(respBody, "calendar-color") || !strings.Contains(respBody, "200") {
		t.Fatalf("expected 200 OK for calendar-color: %s", respBody)
	}
	if !strings.Contains(respBody, "displayname") || !strings.Contains(respBody, "403") {
		t.Fatalf("expected 403 Forbidden for displayname: %s", respBody)
	}
	if stub.updatedColor != "#FF0000FF" || stub.cal.Color != "#FF0000" {
		t.Fatalf("updatedColor = %q, cal.Color = %q", stub.updatedColor, stub.cal.Color)
	}
}

func TestToCaldavCalendarColorPropFind(t *testing.T) {
	homeSet := "/dav/alice@example.com/calendars"
	colored := toCaldavCalendar(&schemas.Calendar{
		ID:        1,
		Name:      "Work",
		Color:     "#1D9BF6",
		SyncToken: "ctag-1",
	}, homeSet)
	if colored.Color != "#1D9BF6" {
		t.Fatalf("toCaldavCalendar Color = %q, want #1D9BF6", colored.Color)
	}

	uncolored := toCaldavCalendar(&schemas.Calendar{
		ID:   2,
		Name: "Empty",
	}, homeSet)
	if uncolored.Color != "" {
		t.Fatalf("toCaldavCalendar Color = %q, want empty", uncolored.Color)
	}

	propfindBody := `<?xml version="1.0" encoding="utf-8"?><d:propfind xmlns:d="DAV:"><d:allprop/></d:propfind>`

	for _, tc := range []struct {
		name      string
		cal       gocaldav.Calendar
		wantColor bool
	}{
		{name: "with color", cal: colored, wantColor: true},
		{name: "without color", cal: uncolored, wantColor: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &gocaldav.Handler{Backend: &stubCaldavBackend{cal: tc.cal}, Prefix: davPrefix}
			req := httptest.NewRequest("PROPFIND", tc.cal.Path+"/", strings.NewReader(propfindBody))
			req.Header.Set("Depth", "0")
			req.Header.Set("Content-Type", "application/xml")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusMultiStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusMultiStatus, rec.Body.String())
			}
			body := rec.Body.String()
			hasColor := strings.Contains(body, "calendar-color") && strings.Contains(body, "http://apple.com/ns/ical/")
			if tc.wantColor && (!hasColor || !strings.Contains(body, "#1D9BF6")) {
				t.Fatalf("expected calendar-color #1D9BF6 in PROPFIND response: %s", body)
			}
			if !tc.wantColor && hasColor {
				t.Fatalf("did not expect calendar-color in PROPFIND response: %s", body)
			}
		})
	}
}

func TestAllDayUTCRangeAndEventToICS(t *testing.T) {
	tokyo, _ := time.LoadLocation("Asia/Tokyo")
	cases := []struct {
		name      string
		evt       *schemas.Event
		wantStart string
		wantEnd   string
	}{
		{
			name: "canonical UTC midnight",
			evt: &schemas.Event{
				UID:      "allday-utc@agenda",
				Title:    "Holiday",
				IsAllDay: true,
				StartAt:  time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC),
				EndAt:    time.Date(2025, 1, 7, 0, 0, 0, 0, time.UTC),
				Timezone: "Asia/Tokyo",
			},
			wantStart: "20250106",
			wantEnd:   "20250107",
		},
		{
			name: "legacy Tokyo bounds",
			evt: &schemas.Event{
				UID:      "allday-jst@agenda",
				Title:    "Legacy Holiday",
				IsAllDay: true,
				StartAt:  time.Date(2025, 1, 6, 0, 0, 0, 0, tokyo).UTC(),
				EndAt:    time.Date(2025, 1, 6, 23, 59, 0, 0, tokyo).UTC(),
				Timezone: "Asia/Tokyo",
			},
			wantStart: "20250106",
			wantEnd:   "20250107",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cal := eventToICS(tc.evt)
			comp := findVEvent(cal)
			if comp == nil {
				t.Fatal("missing VEVENT")
			}
			if got := comp.Props.Get("DTSTART").Value; got != tc.wantStart {
				t.Fatalf("DTSTART = %q, want %q", got, tc.wantStart)
			}
			if got := comp.Props.Get("DTEND").Value; got != tc.wantEnd {
				t.Fatalf("DTEND = %q, want %q", got, tc.wantEnd)
			}
		})
	}
}
