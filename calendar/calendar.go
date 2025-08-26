package calendar

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ChumbaJ/goCalendar/events"
	"github.com/ChumbaJ/goCalendar/logger"
	"github.com/ChumbaJ/goCalendar/reminder"
	"github.com/ChumbaJ/goCalendar/storage"
)

type NotificationScheduler interface {
	Queue(*reminder.Reminder) error 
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

func (c *Calendar) AddEvent(name string, at string) {
	event, err := events.New(name, at);
	if err != nil {
		logger.Error(fmt.Sprintf("failed to create event '%s': %v", name, err))
		
	}

	c.calendarEvents[event.ID] = event;
	logger.Info(fmt.Sprintf("event added: id=%s title=%s", event.ID, event.Title))
}

func (c *Calendar) RemoveEvent(name string) {
	event, err := c.findEventByName(name)
	if err != nil { 
		logger.Error(fmt.Sprintf("remove failed, event not found: %s: %v", name, err))
		return 
	}
	delete(c.calendarEvents, event.ID)
	logger.Info(fmt.Sprintf("event removed: id=%s title=%s", event.ID, event.Title))
}

func (c *Calendar) RenameEvent(name string, newName string) {
	event, err := c.findEventByName(name)
	if err != nil {
		logger.Error(fmt.Sprintf("rename failed, event not found: %s: %v", name, err))
		return;
	}
	event.Title = newName;
	logger.Info(fmt.Sprintf("event renamed: id=%s newTitle=%s", event.ID, newName))
}

func (c *Calendar) SetEventReminder(name string, msg string, after string) {
	event, err := c.findEventByName(name);
	if err != nil {
		logger.Error(fmt.Sprintf("set reminder failed, event not found: %s: %v", name, err))
		return;
	}

	event.AddReminder(msg, after);
	if err := c.scheduler.Queue(event.Reminder); err != nil {
		logger.Error(fmt.Sprintf("queue reminder failed for event '%s': %v", name, err))
		return
	}
	logger.Info(fmt.Sprintf("reminder queued: eventId=%s after=%s", event.ID, after))
}

func (c *Calendar) RemoveEventReminder(name string) {
	event, err := c.findEventByName(name);
	if err != nil {
		logger.Error(fmt.Sprintf("remove reminder failed, event not found: %s: %v", name, err))
	}

	event.RemoveReminder();
	logger.Info(fmt.Sprintf("reminder removed: eventId=%s", event.ID))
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
			logger.Error("Error marshaling event")
			return err
		}
		
		fmt.Printf("Event Name: %s\n%s\n", event.Title, string(eventJSON))
	}

	return nil
}

func (c *Calendar) Save() error {
	data, err := json.Marshal(c.calendarEvents)

	if err != nil {
		logger.Error(fmt.Sprintf("save marshal failed: %v", err))
		return err;
	}

	if err := c.storage.Save(data); err != nil {
		logger.Error(fmt.Sprintf("save to storage failed: %v", err))
		return err
	}
	logger.Info("calendar saved")
	return nil;
}

func (c *Calendar) Load() {
	byteData, readerr := c.storage.Load();
	if readerr != nil {
		logger.Error(fmt.Sprintf("load from storage failed: %v", readerr))
		return;
	}
	
	err := json.Unmarshal(byteData, &c.calendarEvents)

	if err != nil {
		logger.Error(fmt.Sprintf("load unmarshal failed: %v", err))
		return;
	}
	logger.Info("calendar loaded")
}

func (c *Calendar) Help() {
	fmt.Println("Available commands:")
	fmt.Println("  help      		- Shows this help message.")
	fmt.Println("  clear     		- Clears the console.")
	fmt.Println("  add       		- Adds an event with a name and an date argument.")
	fmt.Println("  list      		- Lists all events.")
	fmt.Println("  remove    		- Removes an event with a single name argument.")
	fmt.Println("  update    		- Updates an event. Requires two arguments: name and new name.")
	fmt.Println("  setrem    	- Sets a reminder to an event in a format: event-name message time(the reminder will proke after this time)")
	fmt.Println("  rmrem     	- Removes an event reminder")
	fmt.Println("  testNotif    	- Sends test PUSH notification through OS")
}
