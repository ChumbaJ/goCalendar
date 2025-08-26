package scheduler

import (
	"time"

	"github.com/ChumbaJ/calendarapp/reminder"
)

type Scheduler struct {
	in chan *reminder.Reminder
}

func New() *Scheduler {
	return &Scheduler{in: make(chan *reminder.Reminder)}
}

func (s *Scheduler) Queue(r *reminder.Reminder) error {
	s.in <- r;
	return nil;
}

func (s *Scheduler) Start() {
	for r := range s.in {
		d := time.Until(r.At)
		r.Timer = time.AfterFunc(d, r.Send)
	}
}