package scheduletrigger

import (
	"testing"
	"time"

	"deskmation/internal/model"
)

func TestScheduleTimezoneAndPresets(t *testing.T) {
	current := model.Node{Parameters: map[string]interface{}{"rule": "everyDay", "hour": 9, "minute": 30}}
	schedule, _, err := ParseSchedule(current, map[string]interface{}{"timezone": "Asia/Bangkok"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)
	if next := schedule.Next(now); !next.Equal(now.Add(150 * time.Minute)) {
		t.Fatalf("incorrect next execution: %s", next)
	}
	current.Parameters["rule"], current.Parameters["cronExpression"] = "every5Minutes", "invalid"
	if _, expression, err := ParseSchedule(current, nil); err != nil || expression != "*/5 * * * *" {
		t.Fatalf("preset retained custom expression: %s, %v", expression, err)
	}
	current.Parameters["timezone"] = "invalid"
	if _, _, err := ParseSchedule(current, nil); err == nil {
		t.Fatal("invalid timezone must fail")
	}
}
