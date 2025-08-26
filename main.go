package main

import (
	"fmt"

	"github.com/ChumbaJ/goCalendar/calendar"
	"github.com/ChumbaJ/goCalendar/cmd"
	"github.com/ChumbaJ/goCalendar/logger"

	scheduler "github.com/ChumbaJ/goCalendar/notification-scheduler"
	"github.com/ChumbaJ/goCalendar/storage"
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