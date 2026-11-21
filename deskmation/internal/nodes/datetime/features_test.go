package datetime

import (
	"context"
	"testing"

	"deskmation/internal/model"
)

func TestRoundLocalHourAndDSTDay(t *testing.T) {
	for _, test := range []struct{ date, timezone, unit, want string }{
		{"2026-01-01T12:45:00+05:30", "Asia/Kolkata", "hours", "2026-01-01T12:00:00+05:30"},
		{"2026-03-08T15:30:00-04:00", "America/New_York", "days", "2026-03-08T00:00:00-05:00"},
	} {
		current := &model.Node{Parameters: map[string]interface{}{"action": "roundDate", "date": test.date, "timezone": test.timezone, "unit": test.unit, "format": "RFC3339"}}
		output, err := (&DateTimeNode{}).Execute(context.Background(), nil, current, nil)
		if err != nil || output[0][0].JSON["date"] != test.want {
			t.Fatalf("incorrect local boundary: %+v, %v", output, err)
		}
	}
}

func TestCustomInputWithoutOffsetUsesUTC(t *testing.T) {
	current := &model.Node{Parameters: map[string]interface{}{"action": "formatDate", "date": "09/11/2026 12:30", "inputFormat": "DD/MM/YYYY HH:mm", "timezone": "Asia/Bangkok", "format": "RFC3339"}}
	output, err := (&DateTimeNode{}).Execute(context.Background(), nil, current, nil)
	if err != nil || output[0][0].JSON["date"] != "2026-11-09T19:30:00+07:00" {
		t.Fatalf("incorrect offset-free input: %+v, %v", output, err)
	}
}
