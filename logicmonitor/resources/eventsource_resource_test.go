package resources

import "testing"

func TestEventsource(t *testing.T) {
	if err := Eventsource().InternalValidate(nil, true); err != nil {
		t.Fatal(err)
	}
	for attr := range eventsourceComputed {
		if s := Eventsource().Schema[attr]; s == nil || !s.Computed {
			t.Errorf("%s is sent on create only when configured, so it must be Computed", attr)
		}
	}
}
