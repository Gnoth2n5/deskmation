package datetime

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"deskmation/internal/expr"
	"deskmation/internal/model"
)

func toFloat(v interface{}, defaultVal float64) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case int:
		return float64(val)
	case int64:
		return float64(val)
	default:
		return defaultVal
	}
}

func parseDate(str string) (time.Time, error) {
	trimmed := strings.TrimSpace(str)
	if trimmed == "" || strings.EqualFold(trimmed, "now") {
		return time.Now(), nil
	}

	// Check if integer Unix timestamp
	if n, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		if n > 1e11 {
			// Milliseconds
			return time.UnixMilli(n), nil
		}
		return time.Unix(n, 0), nil
	}

	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02",
		"02/01/2006 15:04:05",
		"02/01/2006",
		"02-01-2006",
		time.RFC1123,
	}

	for _, f := range formats {
		if t, err := time.Parse(f, trimmed); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("không thể nhận diện định dạng ngày tháng từ '%s'", str)
}

func convertFormatPattern(pattern string) string {
	switch pattern {
	case "YYYY-MM-DD HH:mm:ss":
		return "2006-01-02 15:04:05"
	case "YYYY-MM-DD":
		return "2006-01-02"
	case "DD/MM/YYYY":
		return "02/01/2006"
	case "RFC3339":
		return time.RFC3339
	default:
		res := pattern
		res = strings.ReplaceAll(res, "YYYY", "2006")
		res = strings.ReplaceAll(res, "YY", "06")
		res = strings.ReplaceAll(res, "MM", "01")
		res = strings.ReplaceAll(res, "DD", "02")
		res = strings.ReplaceAll(res, "HH", "15")
		res = strings.ReplaceAll(res, "mm", "04")
		res = strings.ReplaceAll(res, "ss", "05")
		return res
	}
}

// Execute thực hiện các thao tác xử lý ngày tháng
func (n *DateTimeNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	action, _ := node.Parameters["action"].(string)
	if action == "" {
		action = "formatDate"
	}
	rawDate, _ := node.Parameters["date"].(string)
	rawSecondDate, _ := node.Parameters["secondDate"].(string)
	formatPattern, _ := node.Parameters["format"].(string)
	if formatPattern == "custom" {
		formatPattern, _ = node.Parameters["customFormat"].(string)
	}
	if formatPattern == "" {
		formatPattern = "YYYY-MM-DD HH:mm:ss"
	}
	layout := convertFormatPattern(formatPattern)

	operation, _ := node.Parameters["operation"].(string)
	amount := toFloat(node.Parameters["amount"], 1)
	unit, _ := node.Parameters["unit"].(string)
	if unit == "" {
		unit = "days"
	}

	tzStr, _ := node.Parameters["timezone"].(string)
	loc := time.Local
	if tzStr != "" && !strings.EqualFold(tzStr, "Local") {
		if strings.EqualFold(tzStr, "UTC") {
			loc = time.UTC
		} else if l, err := time.LoadLocation(tzStr); err == nil {
			loc = l
		}
	}

	outputField, _ := node.Parameters["outputField"].(string)
	if outputField == "" {
		outputField = "date"
	}

	itemsToProcess := inputItems
	if len(itemsToProcess) == 0 {
		itemsToProcess = []model.Item{{JSON: make(map[string]interface{})}}
	}

	var outputItems []model.Item

	for _, item := range itemsToProcess {
		dateStr, _ := expr.EvaluateString(rawDate, item, itemsToProcess, execCtx)
		t, err := parseDate(dateStr)
		if err != nil {
			return nil, err
		}

		resItem := make(map[string]interface{})
		for k, v := range item.JSON {
			resItem[k] = v
		}

		switch action {
		case "formatDate":
			formatted := t.In(loc).Format(layout)
			resItem[outputField] = formatted
			resItem["unix"] = t.Unix()
			resItem["iso"] = t.Format(time.RFC3339)

		case "calculateDate":
			factor := 1
			if operation == "subtract" {
				factor = -1
			}
			amtInt := int(amount) * factor

			var targetTime time.Time
			switch strings.ToLower(unit) {
			case "years":
				targetTime = t.AddDate(amtInt, 0, 0)
			case "months":
				targetTime = t.AddDate(0, amtInt, 0)
			case "days":
				targetTime = t.AddDate(0, 0, amtInt)
			case "hours":
				targetTime = t.Add(time.Duration(amount*float64(factor)) * time.Hour)
			case "minutes":
				targetTime = t.Add(time.Duration(amount*float64(factor)) * time.Minute)
			default: // seconds
				targetTime = t.Add(time.Duration(amount*float64(factor)) * time.Second)
			}

			formatted := targetTime.In(loc).Format(layout)
			resItem[outputField] = formatted
			resItem["unix"] = targetTime.Unix()
			resItem["iso"] = targetTime.Format(time.RFC3339)

		case "timeBetween":
			secondDateStr, _ := expr.EvaluateString(rawSecondDate, item, itemsToProcess, execCtx)
			t2, err := parseDate(secondDateStr)
			if err != nil {
				return nil, err
			}

			diff := t2.Sub(t)
			var diffVal float64

			switch strings.ToLower(unit) {
			case "days":
				diffVal = diff.Hours() / 24.0
			case "hours":
				diffVal = diff.Hours()
			case "minutes":
				diffVal = diff.Minutes()
			case "seconds":
				diffVal = diff.Seconds()
			case "months":
				diffVal = (diff.Hours() / 24.0) / 30.0
			case "years":
				diffVal = (diff.Hours() / 24.0) / 365.0
			default:
				diffVal = diff.Seconds()
			}

			resItem[outputField] = math.Round(diffVal*100) / 100
			resItem["unit"] = unit

		default:
			return nil, fmt.Errorf("thao tác '%s' không được hỗ trợ", action)
		}

		outputItems = append(outputItems, model.Item{JSON: resItem})
	}

	return [][]model.Item{outputItems}, nil
}

