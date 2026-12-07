package mapping

import (
	"context"
	"errors"
	"sync"
	"testing"
)

// allModes gives every mode a mapper that fails with its own reason, so
// a test can tell which mapper was asked.
func allModes() map[Mode]Mapper {
	return map[Mode]Mapper{
		ModeOff:         Disabled(FailureOff),
		ModeOn:          Disabled(FailureNoKey),
		ModeFailStatus:  Disabled(FailureStatus),
		ModeFailTimeout: Disabled(FailureTimeout),
		ModeFailGarbage: Disabled(FailureUnparsable),
	}
}

func reasonOf(t *testing.T, m Mapper) Failure {
	t.Helper()
	_, err := m.Map(context.Background(), "Docker")
	var failure *FailureError
	if !errors.As(err, &failure) {
		t.Fatalf("Map() error = %v, want a *FailureError", err)
	}
	return failure.Reason
}

func TestSwitchAsksTheMapperOfTheCurrentMode(t *testing.T) {
	sw, err := NewSwitch(ModeOff, allModes())
	if err != nil {
		t.Fatalf("NewSwitch() error = %v", err)
	}
	if sw.Mode() != ModeOff || reasonOf(t, sw) != FailureOff {
		t.Errorf("a new switch is in mode %q", sw.Mode())
	}

	wants := map[Mode]Failure{
		ModeOn: FailureNoKey, ModeFailStatus: FailureStatus, ModeFailTimeout: FailureTimeout,
		ModeFailGarbage: FailureUnparsable, ModeOff: FailureOff,
	}
	for mode, want := range wants {
		if err := sw.SetMode(mode); err != nil {
			t.Fatalf("SetMode(%q) error = %v", mode, err)
		}
		if sw.Mode() != mode {
			t.Errorf("Mode() = %q after SetMode(%q)", sw.Mode(), mode)
		}
		if got := reasonOf(t, sw); got != want {
			t.Errorf("in mode %q the switch asked the mapper of %q", mode, got)
		}
	}
}

func TestSwitchRejectsUnknownModes(t *testing.T) {
	sw, err := NewSwitch(ModeOn, allModes())
	if err != nil {
		t.Fatalf("NewSwitch() error = %v", err)
	}
	if err := sw.SetMode("fail-everything"); err == nil {
		t.Error("SetMode() accepted an unknown mode")
	}
	if sw.Mode() != ModeOn {
		t.Errorf("a rejected mode changed the switch to %q", sw.Mode())
	}
	if _, err := NewSwitch("sideways", allModes()); err == nil {
		t.Error("NewSwitch() accepted an unknown starting mode")
	}
}

func TestNewSwitchNeedsAMapperForEveryMode(t *testing.T) {
	for _, missing := range Modes() {
		mappers := allModes()
		delete(mappers, missing)
		if _, err := NewSwitch(ModeOff, mappers); err == nil {
			t.Errorf("NewSwitch() accepted a set without a mapper for %q", missing)
		}
	}
}

func TestEveryModeParsesAndHasALabel(t *testing.T) {
	for _, m := range Modes() {
		parsed, err := ParseMode(string(m))
		if err != nil || parsed != m {
			t.Errorf("ParseMode(%q) = %q, %v", m, parsed, err)
		}
		if m.Label() == "" || m.Label() == string(m) {
			t.Errorf("mode %q has no label", m)
		}
	}
	if _, err := ParseMode("maybe"); err == nil {
		t.Error("ParseMode() accepted an unknown mode")
	}
}

func TestSwitchIsSafeForConcurrentUse(t *testing.T) {
	sw, err := NewSwitch(ModeOff, allModes())
	if err != nil {
		t.Fatalf("NewSwitch() error = %v", err)
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for range 100 {
				_ = sw.SetMode(Modes()[i%len(Modes())])
				_ = sw.Mode()
				_, _ = sw.Map(context.Background(), "Docker")
			}
		})
	}
	wg.Wait()
}
