package event

import "time"

type Event struct {
	text        string
	discription string
	time        time.Time
}

func NewEvent(text string, discription string) *Event {
	return &Event{
		text:        text,
		discription: discription,
		time:        time.Now(),
	}
}
