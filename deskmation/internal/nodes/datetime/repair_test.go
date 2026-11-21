package datetime

import (
	"context"
	"deskmation/internal/model"
	"testing"
)

func TestFractionalHours(t *testing.T) {
	output, err := (&DateTimeNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"action": "calculateDate", "date": "2026-01-01T00:00:00Z", "amount": 1.5, "unit": "hours", "format": "RFC3339", "timezone": "UTC"}}, nil)
	if err != nil || output[0][0].JSON["date"] != "2026-01-01T01:30:00Z" {
		t.Fatalf("fraction lost: %+v, %v", output, err)
	}
}
