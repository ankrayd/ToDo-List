package event

import "fmt"

type EventList struct {
	events []*Event
}

func NewEventList() *EventList {
	return &EventList{
		events: make([]*Event, 0),
	}
}

func (eventList *EventList) Add(event *Event) {
	eventList.events = append(eventList.events, event)
}

func (eventList *EventList) List() {
	fmt.Println("Список событий:")
	for _, t := range eventList.events {
		fmt.Println(t)
	}

}
