package events

import (
	"errors"
	"regexp"
	"time"

	"github.com/ChumbaJ/goCalendar/reminder"
	"github.com/araddon/dateparse"
	"github.com/google/uuid"
)

type Event struct {
	ID 			string
	Title   	string
	StartAt 	time.Time
	Priority 	Priority
	Reminder 	*reminder.Reminder
}

func New(name string, at string) (*Event, error) {
	isValid := ValidateTitle(name);
	if !isValid {
		return &Event{}, errors.New("title length must be from 2 to 10 symbols and can contain only sybmols a-zA-Z0-9")
	}

	t, err := dateparse.ParseAny(at)
	if err != nil {
		return nil, err
	}


	return &Event{
		ID: getNextId(),
		Title: name,
		StartAt: t,
		Priority: "Medium",
		Reminder: nil,
	}, nil;
}

func (e *Event) AddReminder(message string, after string) {
	e.Reminder = reminder.NewReminder(message, after);
}

func (e *Event) RemoveReminder() {
	if e.Reminder == nil {
		return;
	}
	e.Reminder.Stop();
	e.Reminder = nil;
}

func (e *Event) Rename(newTitle string) error {
	if !ValidateTitle(newTitle) {
		return errors.New("title length must be from 2 to 10 symbols and can contain only sybmols a-zA-Z0-9")
	}
	e.Title = newTitle;
	return nil
}

func getNextId() string {
	return uuid.New().String()
}

func ValidateTitle(title string) bool{
	// title length must be from 2 to 10 symbols
	// can contain only sybmols a-zA-Z0-9
	pattern := "^[a-zA-Z0-9 ]{2,10}$";

	matched, err := regexp.MatchString(pattern, title);
	if err != nil {
		return false
	}
	return matched;
}