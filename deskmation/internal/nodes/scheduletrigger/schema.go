package scheduletrigger

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Schedule Trigger
var Properties = []model.PropertyDefinition{
	{
		Name:        "rule",
		DisplayName: "Trigger Rule",
		Type:        "options",
		Default:     "everyMinute",
		Description: "Tần suất kích hoạt tự động",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Every Minute", Value: "everyMinute"},
			{Name: "Every 5 Minutes", Value: "every5Minutes"},
			{Name: "Every Hour", Value: "everyHour"},
			{Name: "Custom Cron Expression", Value: "customCron"},
		},
	},
	{
		Name:        "cronExpression",
		DisplayName: "Cron Expression",
		Type:        "string",
		Default:     "*/5 * * * *",
		Placeholder: "0 9 * * 1-5 (9:00 AM các ngày trong tuần)",
		Description: "Biểu thức Cron định dạng 5 trường chuẩn Linux",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"rule": {"customCron"},
			},
		},
	},
}
