package scheduletrigger

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Schedule Trigger
var Properties = []model.PropertyDefinition{
	{
		Name:        "rule",
		DisplayName: "Trigger Rule",
		Type:        "options",
		Default:     "everyMinute",
		Description: "Schedule frequency",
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
		Placeholder: "0 9 * * 1-5",
		Description: "Custom five-field cron expression",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"rule": {"customCron"},
			},
		},
	},
}

func init() {
	Properties[0].Options = append(Properties[0].Options, model.PropertyOption{Name: "Every day", Value: "everyDay"}, model.PropertyOption{Name: "Every week", Value: "everyWeek"})
	Properties = append(Properties,
		model.PropertyDefinition{Name: "timezone", DisplayName: "Timezone", Type: "string", Placeholder: "Asia/Bangkok", Description: "Leave empty to use the workflow timezone or the system timezone."},
		model.PropertyDefinition{Name: "hour", DisplayName: "Hour", Type: "number", Default: 0, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"rule": {"everyDay", "everyWeek"}}}},
		model.PropertyDefinition{Name: "minute", DisplayName: "Minute", Type: "number", Default: 0, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"rule": {"everyDay", "everyWeek"}}}},
		model.PropertyDefinition{Name: "weekday", DisplayName: "Weekday (0 = Sunday)", Type: "number", Default: 0, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"rule": {"everyWeek"}}}},
	)
}
