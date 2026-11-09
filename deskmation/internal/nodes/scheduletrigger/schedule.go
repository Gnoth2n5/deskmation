package scheduletrigger

import (
	"fmt"
	"time"

	"deskmation/internal/model"
	"deskmation/internal/node"
	"github.com/robfig/cron/v3"
)

func ParseSchedule(current model.Node, settings map[string]interface{}) (cron.Schedule, string, error) {
	rule, _ := current.Parameters["rule"].(string)
	expression, _ := current.Parameters["cronExpression"].(string)
	switch rule {
	case "", "everyMinute":
		expression = "* * * * *"
	case "every5Minutes":
		expression = "*/5 * * * *"
	case "everyHour":
		expression = "0 * * * *"
	case "everyDay", "everyWeek":
		hour := node.ToInt(current.Parameters["hour"], 0)
		minute := node.ToInt(current.Parameters["minute"], 0)
		day := node.ToInt(current.Parameters["weekday"], 0)
		if hour < 0 || hour > 23 || minute < 0 || minute > 59 || day < 0 || day > 6 {
			return nil, "", fmt.Errorf("Schedule time is outside the allowed range")
		}
		expression = fmt.Sprintf("%d %d * * *", minute, hour)
		if rule == "everyWeek" {
			expression = fmt.Sprintf("%d %d * * %d", minute, hour, day)
		}
	case "customCron":
	default:
		expression = rule
	}
	timezone, _ := current.Parameters["timezone"].(string)
	if timezone == "" {
		timezone, _ = settings["timezone"].(string)
	}
	if timezone != "" {
		if _, err := time.LoadLocation(timezone); err != nil {
			return nil, "", fmt.Errorf("Timezone %q is not valid", timezone)
		}
		expression = "CRON_TZ=" + timezone + " " + expression
	}
	schedule, err := cron.ParseStandard(expression)
	return schedule, expression, err
}
