package main

import (
	"fmt"

	"github.com/ChumbaJ/calendarapp/calendar"
	"github.com/ChumbaJ/calendarapp/cmd"
	"github.com/ChumbaJ/calendarapp/logger"

	scheduler "github.com/ChumbaJ/calendarapp/notification-scheduler"
	"github.com/ChumbaJ/calendarapp/storage"
)

func main() {
	file, err := logger.Init()
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close();

	st := storage.NewJsonStorage("./calendar.json")
	
	schedulerService := scheduler.New()
	go schedulerService.Start()

	calendar := calendar.NewCalendar(st, schedulerService)
	defer calendar.Save();
	calendar.Load();

	cli := cmd.New(&calendar);
	cli.Run()
}