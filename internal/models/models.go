package models

import "time"

type Monitor struct {
	ID             int64     `json:"id"`
	URL            string    `json:"url"`
	Interval       int       `json:"interval"`
	Status         string    `json:"status"`
	LastCheck      time.Time `json:"last_check"`
	ResponseTimeMS int       `json:"response_time_mS"`
	History        []Check   `json:"history"`
}

type Check struct {
	TimeStamp      time.Time `json:"time_stamp"`
	Status         string    `json:"status"`
	ResponseTimeMS int       `json:"response_time_mS"`
}

// для списка мониторов без истории
type MonitorSummary struct {
	ID             int64     `json:"id"`
	URL            string    `json:"url"`
	Interval       int       `json:"interval"`
	Status         string    `json:"status"`
	LastCheck      time.Time `json:"last_check"`
	ResponseTimeMS int       `json:"response_time_mS"`
}
