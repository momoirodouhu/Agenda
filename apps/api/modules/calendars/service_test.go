package calendars

import (
	"context"
	"testing"

	"github.com/FacileStudio/tronc/testdb"
	"github.com/momoirodouhu/Agenda/apps/api/schemas"

	"gorm.io/gorm"
)

const testBootstrap = "docker compose up -d db   # or any PostgreSQL 16"

var testDBCfg = testdb.Config{Prefix: "agenda_calendars_test", Migrate: schemas.Migrate}

func openTestDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	url, configured := testdb.URL()
	if !configured {
		testdb.Announce(testBootstrap)
		t.Skip(testdb.SkipReason(testBootstrap))
	}
	db, err := testdb.Open(url, testDBCfg)
	if err != nil {
		t.Fatalf("test database: %v", err)
	}
	if err := testdb.Truncate(db, testDBCfg); err != nil {
		t.Fatalf("reset test database: %v", err)
	}
	return db
}

func TestDeleteCalendarRemovesItsEvents(t *testing.T) {
	db := openTestDatabase(t)
	svc := NewService(db)
	alice := schemas.User{Email: "alice@example.com", Name: "Alice"}
	db.Create(&alice)
	created, err := svc.CreateCalendar(context.Background(), alice.ID, &CreateCalendarRequest{Name: "Work"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	id := created.ID
	evt := schemas.Event{CalendarID: id, UID: "u1", Title: "Task"}
	db.Create(&evt)
	db.Create(&schemas.EventAttendee{EventID: evt.ID, Email: "x@example.com"})

	if err := svc.DeleteCalendar(context.Background(), alice.ID, id); err != nil {
		t.Fatalf("delete: %v", err)
	}
	var events, attendees int64
	db.Model(&schemas.Event{}).Count(&events)
	db.Model(&schemas.EventAttendee{}).Count(&attendees)
	if events != 0 || attendees != 0 {
		t.Fatalf("orphans left: %d events, %d attendees", events, attendees)
	}
}
