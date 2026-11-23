package datetime

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Date & Time
var Properties = []model.PropertyDefinition{
	{
		Name:        "action",
		DisplayName: "Action",
		Type:        "options",
		Default:     "formatDate",
		Description: "Action to perform",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Format a Date", Value: "formatDate"},
			{Name: "Add / Subtract Time (Calculate)", Value: "calculateDate"},
			{Name: "Time Between Two Dates", Value: "timeBetween"},
		},
	},
	{
		Name:        "date",
		DisplayName: "Date",
		Type:        "string",
		Default:     "",
		Placeholder: "2026-01-01T12:00:00Z",
		Description: "Date to process. Use an ISO date, a timestamp, or now.",
	},
	{
		Name:        "secondDate",
		DisplayName: "Second Date",
		Type:        "string",
		Default:     "",
		Placeholder: "now",
		Description: "Second date for the time difference",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"timeBetween"},
			},
		},
	},
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "add",
		Description: "Operation to perform",
		Options: []model.PropertyOption{
			{Name: "Add Time", Value: "add"},
			{Name: "Subtract Time", Value: "subtract"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"calculateDate"},
			},
		},
	},
	{
		Name:        "amount",
		DisplayName: "Amount",
		Type:        "number",
		Default:     1,
		Description: "Duration or amount to add or subtract",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"calculateDate"},
			},
		},
	},
	{
		Name:        "unit",
		DisplayName: "Unit",
		Type:        "options",
		Default:     "days",
		Description: "Time unit",
		Options: []model.PropertyOption{
			{Name: "Seconds", Value: "seconds"},
			{Name: "Minutes", Value: "minutes"},
			{Name: "Hours", Value: "hours"},
			{Name: "Days", Value: "days"},
			{Name: "Months", Value: "months"},
			{Name: "Years", Value: "years"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"calculateDate", "timeBetween"},
			},
		},
	},
	{
		Name:        "format",
		DisplayName: "Output Format",
		Type:        "options",
		Default:     "YYYY-MM-DD HH:mm:ss",
		Description: "Date output format",
		Options: []model.PropertyOption{
			{Name: "YYYY-MM-DD HH:mm:ss", Value: "YYYY-MM-DD HH:mm:ss"},
			{Name: "YYYY-MM-DD", Value: "YYYY-MM-DD"},
			{Name: "DD/MM/YYYY", Value: "DD/MM/YYYY"},
			{Name: "RFC3339 (ISO 8601)", Value: "RFC3339"},
			{Name: "Custom", Value: "custom"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"action": {"formatDate", "calculateDate"},
			},
		},
	},
	{
		Name:        "customFormat",
		DisplayName: "Custom Format Pattern",
		Type:        "string",
		Default:     "2006-01-02 15:04:05",
		Placeholder: "YYYY/MM/DD",
		Description: "Custom date format",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"format": {"custom"},
			},
		},
	},
	{
		Name:        "timezone",
		DisplayName: "Timezone",
		Type:        "string",
		Default:     "Local",
		Placeholder: "Local, UTC, Asia/Ho_Chi_Minh",
		Description: "IANA timezone, such as UTC or Asia/Bangkok",
	},
	{
		Name:        "outputField",
		DisplayName: "Output Field Name",
		Type:        "string",
		Default:     "date",
		Placeholder: "date",
		Description: "JSON field for the result",
	},
}

func init() {
	Properties[0].Options = append(Properties[0].Options, model.PropertyOption{Name: "Extract date part", Value: "extractPart"}, model.PropertyOption{Name: "Round a date", Value: "roundDate"})
	Properties = append(Properties,
		model.PropertyDefinition{Name: "inputFormat", DisplayName: "Input format", Type: "string", Placeholder: "DD/MM/YYYY", Description: "Leave empty to detect the date format. Dates without offsets use UTC."},
		model.PropertyDefinition{Name: "part", DisplayName: "Date part", Type: "options", Default: "year", Options: []model.PropertyOption{{Name: "Year", Value: "year"}, {Name: "Month", Value: "month"}, {Name: "Day", Value: "day"}, {Name: "Weekday", Value: "weekday"}, {Name: "Hour", Value: "hour"}, {Name: "Minute", Value: "minute"}, {Name: "Second", Value: "second"}}, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"action": {"extractPart"}}}},
		model.PropertyDefinition{Name: "roundMode", DisplayName: "Round", Type: "options", Default: "down", Options: []model.PropertyOption{{Name: "Down", Value: "down"}, {Name: "Up", Value: "up"}, {Name: "Nearest", Value: "nearest"}}, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"action": {"roundDate"}}}},
	)
}

func init() {
	for i := range Properties {
		switch Properties[i].Name {
		case "unit":
			Properties[i].DisplayOptions.Show["action"] = []interface{}{"calculateDate", "timeBetween", "roundDate"}
		case "format":
			Properties[i].DisplayOptions.Show["action"] = []interface{}{"formatDate", "calculateDate", "roundDate"}
		case "customFormat":
			Properties[i].DisplayOptions.Show["action"] = []interface{}{"formatDate", "calculateDate", "roundDate"}
		}
	}
}
