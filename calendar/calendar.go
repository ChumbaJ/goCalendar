package calendar

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/ChumbaJ/calendarapp/events"
	"github.com/ChumbaJ/calendarapp/logger"
	"github.com/ChumbaJ/calendarapp/reminder"
	"github.com/ChumbaJ/calendarapp/storage"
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
		fmt.Println(err)
	}

	c.calendarEvents[event.ID] = event;
}

func (c *Calendar) RemoveEvent(name string) {
	event, err := c.findEventByName(name)
	if err != nil { return }
	delete(c.calendarEvents, event.ID)
}

func (c *Calendar) RenameEvent(name string, newName string) {
	event, err := c.findEventByName(name)
	if err != nil {
		fmt.Println(err)
		return;
	}
	event.Title = newName;
}

func (c *Calendar) SetEventReminder(name string, msg string, after string) {
	event, err := c.findEventByName(name);
	if err != nil {
		fmt.Println(err)
		return;
	}

	event.AddReminder(msg, after);
	c.scheduler.Queue(event.Reminder) // MIND THIS
	fmt.Println("Notification set to queue");
}

func (c *Calendar) RemoveEventReminder(name string) {
	event, err := c.findEventByName(name);
	if err != nil {
		fmt.Println(err)
	}

	event.RemoveReminder();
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
			fmt.Println("Error marshalling event:", err)
			return err
		}
		
		fmt.Printf("Event Name: %s\n%s\n", event.Title, string(eventJSON))
	}

	return nil
}

func (c *Calendar) Save() error {
	data, err := json.Marshal(c.calendarEvents)

	if err != nil {
		fmt.Println(err);
		return err;
	}

	c.storage.Save(data);
	return nil;
}

func (c *Calendar) Load() {
	byteData, readerr := os.ReadFile(c.storage.GetFilename());
	if readerr != nil {
		fmt.Println(readerr);
		return;
	}
	
	err := json.Unmarshal(byteData, &c.calendarEvents)

	if err != nil {
		fmt.Println(err)
		return;
	}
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
	fmt.Println("  rmrem    	- Removes an event reminder")
	fmt.Println("  testNotif    	- Sends test PUSH notification through OS")
}
