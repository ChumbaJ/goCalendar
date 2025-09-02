package reminder

import (
	"fmt"
	"strings"
	"time"
)

type Reminder struct {
	Message 	string 		`json:"message"`
	At     		time.Time	`json:"at"`
	Sent		bool		`json:"sent"`
	Timer		*time.Timer	`json:"-"`
}

func NewReminder(msg string, after string) *Reminder {
	dur, err := parseHumanDuration(after)
	
	if err != nil {
		return &Reminder{
			Message: 	msg,	
			At: 		time.Now(),	
			Sent: 		false,
			Timer: 		nil,
		}
	}

	timeAt := time.Now().Add(dur);

	return &Reminder{
		Message: 	msg,
		At: 		timeAt,
		Sent: 		false,
		Timer: 		nil,
	}
}

func (r *Reminder) Send() {
	if r.Sent {
		return;
	}

	r.sendPushNotification(r.Message);
	r.Sent = true;
}

func (r *Reminder) Stop() {
	if r == nil {
		return;
	}
	if r.Timer == nil {
		return;
	}
	r.Timer.Stop();
}

func parseHumanDuration(s string) (time.Duration, error) {
	x := strings.TrimSpace(strings.ToLower(s))
	x = strings.TrimPrefix(x, "in ")

	x = strings.NewReplacer(
		" ", "",
		"hours", "h", "hour", "h", "hrs", "h", "hr", "h",
		"minutes", "m", "minute", "m", "mins", "m", "min", "m",
		"seconds", "s", "second", "s", "secs", "s", "sec", "s",
	).Replace(x)

	return time.ParseDuration(x)
}


func (r *Reminder) sendPushNotification(msg string) error {
	_ = platformNotify(msg)
	fmt.Println(msg)
	return nil
}