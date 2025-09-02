package calendar

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"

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
    if c.titleExists(name) {
        return fmt.Errorf("event with title %q already exists", name)
    }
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
	if event.Title == newName {
		return nil
	}
	if c.titleExists(newName) {
		return fmt.Errorf("event with title %q already exists", newName)
	}
	if err := event.Rename(newName); err != nil {
		return err
	}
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

func (c *Calendar) titleExists(title string) bool {
    for _, e := range c.calendarEvents {
        if e.Title == title {
            return true
        }
    }
    return false
}

func (c *Calendar) List() error {
	if len(c.calendarEvents) == 0 {
		fmt.Println("No events yet.")
		return nil
	}

	var list []*events.Event
	for _, e := range c.calendarEvents {
		list = append(list, e)
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].StartAt.Before(list[j].StartAt)
	})

	for _, e := range list {
		when := e.StartAt.Format("Mon, 02 Jan 2006 15:04")
		fmt.Printf("• %s\n", e.Title)
		fmt.Printf("  When: %s\n", when)
		fmt.Printf("  Priority: %s\n", e.Priority)

		if e.Reminder != nil {
			rWhen := e.Reminder.At.Format("02 Jan 2006 15:04")
			status := "not sent"
			if e.Reminder.Sent {
				status = "sent"
			}
			fmt.Printf("  Reminder: %q at %s (%s)\n", e.Reminder.Message, rWhen, status)
		} else {
			fmt.Printf("  Reminder: none\n")
		}

		fmt.Println("")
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
