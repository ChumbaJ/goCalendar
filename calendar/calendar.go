package calendar

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ChumbaJ/goCalendar/events"
	"github.com/ChumbaJ/goCalendar/reminder"
	"github.com/ChumbaJ/goCalendar/storage"
)

type NotificationScheduler interface {
	Queue(*reminder.Reminder) error 
	Restore([]*reminder.Reminder) error
}

type Calendar struct {
	calendarEvents 	map[string]*events.Event
	storage 		storage.Store
	scheduler 		NotificationScheduler
}

func NewCalendar(s storage.Store, sch NotificationScheduler) Calendar {
	return Calendar{
		calendarEvents: make(map[string]*events.Event),
		storage: s,
		scheduler: sch,
	}
}

func (c *Calendar) AddEvent(name string, at string) error {
	event, err := events.New(name, at);
	if err != nil {
		return fmt.Errorf("create event %q failed: %w", name, err)
	}

	c.calendarEvents[event.ID] = event;
	return nil
}

func (c *Calendar) RemoveEvent(name string) error {
	event, err := c.findEventByName(name)
	if err != nil { 
		return fmt.Errorf("remove event %q failed: %w", name, err)
	}
	delete(c.calendarEvents, event.ID)
	return nil
}

func (c *Calendar) RenameEvent(name string, newName string) error {
	event, err := c.findEventByName(name)
	if err != nil {
		return fmt.Errorf("rename event %q failed: %w", name, err)
	}
	event.Title = newName;
	return nil
}

func (c *Calendar) SetEventReminder(name string, msg string, after string) error {
	event, err := c.findEventByName(name);
	if err != nil {
		return fmt.Errorf("set reminder for %q failed: %w", name, err)
	}

	event.AddReminder(msg, after);
	if err := c.scheduler.Queue(event.Reminder); err != nil {
		return fmt.Errorf("queue reminder for %q failed: %w", name, err)
	}
	return nil
}

func (c *Calendar) RemoveEventReminder(name string) error {
	event, err := c.findEventByName(name);
	if err != nil {
		return fmt.Errorf("remove reminder for %q failed: %w", name, err)
	}

	event.RemoveReminder();
	return nil
}

func (c *Calendar) findEventByName(name string) (*events.Event, error) {
	for _, event := range c.calendarEvents {
		if event.Title == name {
			return event, nil;
		}
	}

	err := errors.New("event not found")
	return &events.Event{}, fmt.Errorf("can't find event by name: %w", err);
}

func (c *Calendar) List() error {
	for _, event := range c.calendarEvents {
		eventJSON, err := json.MarshalIndent(event, "", "\t")
		if err != nil {
			return fmt.Errorf("marshal event %q failed: %w", event.Title, err)
		}
		
		fmt.Printf("Event Name: %s\n%s\n", event.Title, string(eventJSON))
	}

	return nil
}

func (c *Calendar) Save() error {
	data, err := json.Marshal(c.calendarEvents)

	if err != nil {
		return fmt.Errorf("save marshal failed: %w", err)
	}

	if err := c.storage.Save(data); err != nil {
		return fmt.Errorf("save to storage failed: %w", err)
	}

	return nil;
}

func (c *Calendar) Load() error {
	byteData, readerr := c.storage.Load();
	if readerr != nil {
		return fmt.Errorf("load from storage failed: %w", readerr)
	}
	
	err := json.Unmarshal(byteData, &c.calendarEvents)

	if err != nil {
		return fmt.Errorf("load unmarshal failed: %w", err)
	}
	

	// Reschedule
	var reminders []*reminder.Reminder;
	for _, e := range c.calendarEvents {
		reminders = append(reminders, e.Reminder)
	}

	err = c.scheduler.Restore(reminders)
	if err != nil {
		return fmt.Errorf("failed to restore reminders: %w", err)
	}

	return nil
}
