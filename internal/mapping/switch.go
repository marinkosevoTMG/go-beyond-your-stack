package mapping

import (
	"context"
	"fmt"
	"slices"
	"sync"
)

// Mode says what stands in the LLM's place.
type Mode string

// The modes. The fail modes run the real LLM client against an endpoint
// that misbehaves on purpose, to show what a failure looks like.
const (
	ModeOff         Mode = "off"
	ModeOn          Mode = "on"
	ModeFailStatus  Mode = "fail-status"
	ModeFailTimeout Mode = "fail-timeout"
	ModeFailGarbage Mode = "fail-garbage"
)

var modeLabels = map[Mode]string{
	ModeOff:         "Off",
	ModeOn:          "On",
	ModeFailStatus:  "Fail: error status",
	ModeFailTimeout: "Fail: no answer in time",
	ModeFailGarbage: "Fail: unreadable answer",
}

// Modes returns every mode, in the order they are offered.
func Modes() []Mode {
	return []Mode{ModeOff, ModeOn, ModeFailStatus, ModeFailTimeout, ModeFailGarbage}
}

// ParseMode returns the mode with the given name.
func ParseMode(name string) (Mode, error) {
	if m := Mode(name); slices.Contains(Modes(), m) {
		return m, nil
	}
	return "", fmt.Errorf("unknown LLM mode %q", name)
}

// Label returns the mode's name for a page.
func (m Mode) Label() string {
	if label, ok := modeLabels[m]; ok {
		return label
	}
	return string(m)
}

// Switch is a Mapper whose behaviour can be changed while the service
// runs: it passes every call to the mapper of its current mode. It is
// safe for use by several goroutines. The mode is held in memory only.
type Switch struct {
	mappers map[Mode]Mapper

	mu   sync.RWMutex // guards mode
	mode Mode
}

// NewSwitch returns a Switch in the starting mode. mappers must hold one
// mapper for every mode.
func NewSwitch(start Mode, mappers map[Mode]Mapper) (*Switch, error) {
	if _, err := ParseMode(string(start)); err != nil {
		return nil, err
	}
	for _, m := range Modes() {
		if mappers[m] == nil {
			return nil, fmt.Errorf("no mapper for LLM mode %q", m)
		}
	}
	return &Switch{mappers: mappers, mode: start}, nil
}

// Mode returns the current mode.
func (s *Switch) Mode() Mode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.mode
}

// SetMode changes the mode for every call that starts after it.
func (s *Switch) SetMode(m Mode) error {
	if _, err := ParseMode(string(m)); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mode = m
	return nil
}

// Map asks the mapper of the current mode.
func (s *Switch) Map(ctx context.Context, text string) (Proposal, error) {
	return s.mappers[s.Mode()].Map(ctx, text)
}
