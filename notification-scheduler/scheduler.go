package scheduler

import (
	"time"

	"github.com/ChumbaJ/goCalendar/logger"
	"github.com/ChumbaJ/goCalendar/reminder"
)

type Scheduler struct {
	in chan *reminder.Reminder
}

func New() *Scheduler {
	return &Scheduler{in: make(chan *reminder.Reminder, 64)}
}

func (s *Scheduler) Queue(r *reminder.Reminder) error {
	s.in <- r;
	logger.Info("scheduler: reminder queued")
	return nil;
}

func (s *Scheduler) Start() {
	for r := range s.in {
		d := time.Until(r.At)

		r.Timer = time.AfterFunc(d, r.Send)
		logger.Info("scheduler: reminder scheduled")
	}
}

func (s *Scheduler) Restore(reminders []*reminder.Reminder) error {
	var lastErr error
	for _, r := range reminders {
		if r == nil { continue }
		if r.Sent { continue }
		err := s.Queue(r)
		if err != nil {
			logger.Error("scheduler: failed to queue reminder: " + err.Error())
			lastErr = err
		}
	}
	return lastErr
}