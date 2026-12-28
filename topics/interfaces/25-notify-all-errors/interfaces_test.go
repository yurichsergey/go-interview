package exercise

import (
	"errors"
	"reflect"
	"testing"
)

// fakeNotifier records every message it receives and returns err.
type fakeNotifier struct {
	err  error
	seen []string
}

func (f *fakeNotifier) Notify(msg string) error {
	f.seen = append(f.seen, msg)
	return f.err
}

func TestNotifyAllSuccess(t *testing.T) {
	a, b := &fakeNotifier{}, &fakeNotifier{}
	if err := NotifyAll([]Notifier{a, b}, "deploy"); err != nil {
		t.Errorf("NotifyAll() = %v, want nil", err)
	}
	for _, n := range []*fakeNotifier{a, b} {
		if !reflect.DeepEqual(n.seen, []string{"deploy"}) {
			t.Errorf("seen = %v, want [deploy]", n.seen)
		}
	}
}

func TestNotifyAllNoNotifiers(t *testing.T) {
	if err := NotifyAll(nil, "deploy"); err != nil {
		t.Errorf("NotifyAll(nil) = %v, want nil", err)
	}
}

func TestNotifyAllKeepsGoingAfterFailure(t *testing.T) {
	errEmail := errors.New("email down")
	errSMS := errors.New("sms down")

	ok := &fakeNotifier{}
	bad := &fakeNotifier{err: errEmail}
	alsoBad := &fakeNotifier{err: errSMS}

	err := NotifyAll([]Notifier{ok, bad, alsoBad}, "deploy")
	if !errors.Is(err, errEmail) {
		t.Errorf("error %v does not contain %v", err, errEmail)
	}
	if !errors.Is(err, errSMS) {
		t.Errorf("error %v does not contain %v", err, errSMS)
	}
	// The notifier after the first failure must still be called.
	if !reflect.DeepEqual(alsoBad.seen, []string{"deploy"}) {
		t.Errorf("notifier after a failure saw %v, want [deploy]", alsoBad.seen)
	}
}
