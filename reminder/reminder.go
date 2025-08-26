package reminder

import (
	"fmt"
	"os/exec"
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

// func (r *Reminder) Start() {
// 	d := time.Until(r.At)
// 	r.timer = time.AfterFunc(d, r.Send);
// }

func (r *Reminder) Stop() {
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
	cmd := exec.Command("powershell", "-Command", fmt.Sprintf(`New-BurntToastNotification -Text "Test Notification", "%s"`, msg))

	err := cmd.Run();

	if err != nil {
		
		return fmt.Errorf("error while sending notification: %w", err)
	}
	
	return nil;
}