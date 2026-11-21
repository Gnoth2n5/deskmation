package datetime

import (
	"context"
	"testing"
	"time"

	"deskmation/internal/model"
)

func TestDateTime_FormatDate(t *testing.T) {
	n := &DateTimeNode{}
	nodeDef := &model.Node{
		ID:   "dt_format",
		Type: "deskmation.dateTime",
		Parameters: map[string]interface{}{
			"action":   "formatDate",
			"date":     "2026-11-02T15:30:00Z",
			"format":   "YYYY-MM-DD",
			"timezone": "UTC",
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, nil)
	if err != nil {
		t.Fatalf("FormatDate failed: %v", err)
	}

	if res[0][0].JSON["date"] != "2026-11-02" {
		t.Errorf("Expected 2026-11-02, got %v", res[0][0].JSON["date"])
	}
}

func TestDateTime_CalculateDate(t *testing.T) {
	n := &DateTimeNode{}
	nodeDef := &model.Node{
		ID:   "dt_calc",
		Type: "deskmation.dateTime",
		Parameters: map[string]interface{}{
			"action":    "calculateDate",
			"date":      "2026-01-01T00:00:00Z",
			"operation": "add",
			"amount":    10,
			"unit":      "days",
			"format":    "YYYY-MM-DD",
			"timezone":  "UTC",
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, nil)
	if err != nil {
		t.Fatalf("CalculateDate failed: %v", err)
	}

	if res[0][0].JSON["date"] != "2026-01-11" {
		t.Errorf("Expected 2026-01-11, got %v", res[0][0].JSON["date"])
	}
}

func TestDateTime_TimeBetween(t *testing.T) {
	n := &DateTimeNode{}
	nodeDef := &model.Node{
		ID:   "dt_between",
		Type: "deskmation.dateTime",
		Parameters: map[string]interface{}{
			"action":      "timeBetween",
			"date":        "2026-01-01T00:00:00Z",
			"secondDate":  "2026-01-06T00:00:00Z",
			"unit":        "days",
			"outputField": "daysDiff",
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, nil)
	if err != nil {
		t.Fatalf("TimeBetween failed: %v", err)
	}

	diff, ok := res[0][0].JSON["daysDiff"].(float64)
	if !ok || diff != 5 {
		t.Errorf("Expected 5 days difference, got %v", res[0][0].JSON["daysDiff"])
	}
}

func TestDateTime_UnixTimestamp(t *testing.T) {
	n := &DateTimeNode{}
	now := time.Now()
	nodeDef := &model.Node{
		ID:   "dt_unix",
		Type: "deskmation.dateTime",
		Parameters: map[string]interface{}{
			"action":   "formatDate",
			"date":     now.Unix(),
			"format":   "RFC3339",
			"timezone": "UTC",
		},
	}

	res, err := n.Execute(context.Background(), nil, nodeDef, nil)
	if err != nil {
		t.Fatalf("Format unix failed: %v", err)
	}

	if res[0][0].JSON["unix"] != now.Unix() {
		t.Errorf("Expected %d, got %v", now.Unix(), res[0][0].JSON["unix"])
	}
}

