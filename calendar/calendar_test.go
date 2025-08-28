package calendar

import (
	"testing"

	"github.com/ChumbaJ/goCalendar/reminder"
)

type fakeStore struct {
	data []byte
}

func (f *fakeStore) Save(b []byte) error {
	f.data = append([]byte(nil), b...)
	return nil
}

func (f *fakeStore) Load() ([]byte, error) {
	return append([]byte(nil), f.data...), nil
}

func (f *fakeStore) GetFilename() string { return "fake.json" }

type fakeScheduler struct {
	queued []*reminder.Reminder
}

func (s *fakeScheduler) Queue(r *reminder.Reminder) error {
	s.queued = append(s.queued, r)
	return nil
}

func (s *fakeScheduler) Restore(r []*reminder.Reminder) error {
	return nil
}

func TestAddEvent_Success(t *testing.T) {
	st := &fakeStore{}
	sch := &fakeScheduler{}
	cal := NewCalendar(st, sch)

	err := cal.AddEvent("Meeting", "2025-01-01")
	if err != nil {
		t.Errorf("addEvent returned error: %v", err)
	}


	if err := cal.Save(); err != nil {
		t.Errorf("save returned error: %v", err)
	}
	if len(st.data) == 0 {
		t.Errorf("expected saved data, got empty")
	}
}

func TestRemoveEvent_NotFound(t *testing.T) {
	st := &fakeStore{}
	sch := &fakeScheduler{}
	cal := NewCalendar(st, sch)

	err := cal.RemoveEvent("NoSuch")
	if err == nil {
		t.Errorf("expected error for missing event, got nil")
	}
}
