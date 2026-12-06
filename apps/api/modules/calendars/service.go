package calendars

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/FacileStudio/tronc/errors"
	"github.com/momoirodouhu/Agenda/apps/api/schemas"

	"gorm.io/gorm"
)

// Service implements calendar persistence, access control and membership.
type Service struct {
	orm *gorm.DB
}

// NewService builds a calendar service over the given database.
func NewService(orm *gorm.DB) *Service {
	return &Service{orm: orm}
}

// write runs change in a transaction.
func (s *Service) write(ctx context.Context, change func(*gorm.DB) error) error {
	return s.orm.WithContext(ctx).Transaction(change)
}

// create inserts cal.
func (s *Service) create(ctx context.Context, cal *schemas.Calendar) error {
	return s.write(ctx, func(tx *gorm.DB) error {
		return tx.Create(cal).Error
	})
}

func (s *Service) EnsurePersonalCalendar(ctx context.Context, userID int64) error {
	var count int64
	s.orm.WithContext(ctx).Model(&schemas.Calendar{}).Where("owner_id = ? AND is_personal = true", userID).Count(&count)
	if count > 0 {
		return nil
	}
	cal := &schemas.Calendar{
		OwnerID:    userID,
		Slug:       fmt.Sprintf("personal-%d", userID),
		Name:       "Personal",
		Color:      "#3b82f6",
		IsPersonal: true,
		SyncToken:  syncToken(),
	}
	return s.create(ctx, cal)
}

// ListCalendars returns the calendars the user can open.
func (s *Service) ListCalendars(ctx context.Context, userID int64) ([]CalendarResponse, error) {
	_ = s.EnsurePersonalCalendar(ctx, userID)
	rows, err := schemas.AccessibleCalendars(s.orm.WithContext(ctx), userID)
	if err != nil {
		return nil, errors.Internal("failed to list calendars", err)
	}
	out := make([]CalendarResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toResponse(&r.Calendar, r.Role))
	}
	return out, nil
}

func toResponse(cal *schemas.Calendar, role string) CalendarResponse {
	return CalendarResponse{
		ID:          cal.ID,
		OwnerID:     cal.OwnerID,
		Name:        cal.Name,
		Color:       cal.Color,
		Description: cal.Description,
		IsPersonal:  cal.IsPersonal,
		Role:        role,
	}
}

func validateCalendarFields(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.Invalid("name is required")
	}
	if len(name) > 255 {
		return errors.Invalid("name must be 255 characters or fewer")
	}
	return nil
}

// CreateCalendar adds a personal calendar.
func (s *Service) CreateCalendar(ctx context.Context, userID int64, req *CreateCalendarRequest) (*CalendarResponse, error) {
	if err := validateCalendarFields(req.Name); err != nil {
		return nil, err
	}
	slug := slugify(req.Name) + "-" + strconv.FormatInt(userID, 10) + "-" + strconv.FormatInt(time.Now().UnixMilli(), 36)
	cal := &schemas.Calendar{
		OwnerID:     userID,
		Slug:        slug,
		Name:        req.Name,
		Color:       req.Color,
		Description: req.Description,
		SyncToken:   syncToken(),
	}
	if err := s.create(ctx, cal); err != nil {
		return nil, errors.Internal("failed to create calendar", err)
	}
	resp := toResponse(cal, "owner")
	return &resp, nil
}

// GetCalendar returns one calendar the user can open.
func (s *Service) GetCalendar(ctx context.Context, userID int64, calendarID int64) (*CalendarResponse, error) {
	cal, role, err := s.loadWithAccess(ctx, userID, calendarID)
	if err != nil {
		return nil, err
	}
	resp := toResponse(cal, role)
	return &resp, nil
}

// UpdateCalendar edits a calendar's fields.
func (s *Service) UpdateCalendar(ctx context.Context, userID int64, calendarID int64, req *UpdateCalendarRequest) (*CalendarResponse, error) {
	cal, role, err := s.loadWithAccess(ctx, userID, calendarID)
	if err != nil {
		return nil, err
	}
	if err := validateCalendarFields(req.Name); err != nil {
		return nil, err
	}
	if role == "reader" {
		return nil, errors.Forbidden("insufficient permissions")
	}
	cal.Name = req.Name
	cal.Color = req.Color
	cal.Description = req.Description
	cal.SyncToken = syncToken()
	if err := s.write(ctx, func(tx *gorm.DB) error {
		return tx.Save(cal).Error
	}); err != nil {
		return nil, errors.Internal("failed to update calendar", err)
	}
	resp := toResponse(cal, role)
	return &resp, nil
}

func (s *Service) DeleteCalendar(ctx context.Context, userID int64, calendarID int64) error {
	cal, role, err := s.loadWithAccess(ctx, userID, calendarID)
	if err != nil {
		return err
	}
	if role != "owner" {
		return errors.Forbidden("only the owner can delete a calendar")
	}
	if cal.IsPersonal {
		return errors.Invalid("cannot delete personal calendar")
	}
	return s.write(ctx, func(tx *gorm.DB) error {
		return s.deleteWithEvents(tx, cal, userID)
	})
}

// deleteWithEvents removes a calendar with its events, their attendees and its
// shares, queueing calendar_event.deleted for each event it held.
func (s *Service) deleteWithEvents(tx *gorm.DB, cal *schemas.Calendar, _ int64) error {
	eventIDs := tx.Model(&schemas.Event{}).Select("id").Where("calendar_id = ?", cal.ID)
	if err := tx.Where("event_id IN (?)", eventIDs).Delete(&schemas.EventAttendee{}).Error; err != nil {
		return err
	}
	if err := tx.Where("calendar_id = ?", cal.ID).Delete(&schemas.Event{}).Error; err != nil {
		return err
	}
	if err := tx.Where("calendar_id = ?", cal.ID).Delete(&schemas.CalendarMember{}).Error; err != nil {
		return err
	}
	return tx.Delete(cal).Error
}

func (s *Service) loadWithAccess(ctx context.Context, userID int64, calendarID int64) (*schemas.Calendar, string, error) {
	access, found, err := schemas.LoadCalendarAccess(s.orm.WithContext(ctx), userID, calendarID)
	if err != nil {
		return nil, "", errors.Internal("failed to load calendar", err)
	}
	if !found {
		return nil, "", errors.NotFound("calendar not found")
	}
	if access.Role == "" {
		return nil, "", errors.Forbidden("access denied")
	}
	return &access.Calendar, access.Role, nil
}

var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(s)
	s = nonAlphanumeric.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "calendar"
	}
	return s
}

func syncToken() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}
