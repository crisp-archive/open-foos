package model

// Participants types
const (
	Single = iota + 1
	Double
	DrawYourPartner // Single person to join double
)

// Event types
const (
	SwissSystem = iota + 1
	RoundRobin
	Rounds
	MonsterDYP
	Elimination
	DoubleElimination
	LastManStanding
)

// EventParticipants pairs
var EventParticipants = map[int][]int{
	MonsterDYP: {DrawYourPartner},
}

// Event .
type Event struct {
	Name string
	Mode int
}

// NewEvent .
func NewEvent(mode int) *Event {
	return &Event{
		Mode: mode,
	}
}
