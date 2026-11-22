package httprequest

import "deskmation/internal/model"

// Properties định nghĩa toàn bộ schema cấu hình cho node HTTP Request
var Properties = []model.PropertyDefinition{
	{
		Name:        "executeMode",
		DisplayName: "Execution Mode",
		Type:        "options",
		Default:     "all",
		Description: "Run once or process each input item",
		Options: []model.PropertyOption{
			{Name: "Run Once for All Items (Batch)", Value: "all"},
			{Name: "Run for Each Item (Looping)", Value: "eachItem"},
		},
	},
	{
		Name:        "concurrency",
		DisplayName: "Concurrency (Parallel Workers)",
		Type:        "number",
		Default:     5,
		Description: "Number of requests to run at the same time. Use 1 to 10 workers.",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"executeMode": {"eachItem"},
			},
		},
	},
	{
		Name:        "url",
		DisplayName: "URL",
		Type:        "string",
		Default:     "https://httpbin.org/json",
		Placeholder: "https://api.example.com/data",
		Description: "HTTP endpoint to request",
		Required:    true,
	},
	{
		Name:        "method",
		DisplayName: "Method",
		Type:        "options",
		Default:     "GET",
		Description: "HTTP method",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "GET", Value: "GET"},
			{Name: "POST", Value: "POST"},
			{Name: "PUT", Value: "PUT"},
			{Name: "DELETE", Value: "DELETE"},
			{Name: "PATCH", Value: "PATCH"},
		},
	},
	{
		Name:        "responseFormat",
		DisplayName: "Response Format",
		Type:        "options",
		Default:     "json",
		Description: "Return JSON, text, or a downloaded file",
		Options: []model.PropertyOption{
			{Name: "JSON / Text Response", Value: "json"},
			{Name: "File / Binary (Download Stream)", Value: "file"},
		},
	},
	{
		Name:        "queryParameters",
		DisplayName: "Query Parameters (Key-Value Builder)",
		Type:        "fixedCollection",
		Placeholder: "Parameter Name (vd: limit, page)",
		Description: "URL query parameters. Values support expressions.",
	},
	{
		Name:        "headerParameters",
		DisplayName: "Headers (Key-Value Builder)",
		Type:        "fixedCollection",
		Placeholder: "Header Name (vd: Accept, X-API-KEY)",
		Description: "HTTP headers. Values support expressions.",
	},
	{
		Name:        "headers",
		DisplayName: "Custom Headers (JSON Text)",
		Type:        "json",
		Default:     "{}",
		Placeholder: `{"Accept": "application/json", "User-Agent": "Deskmation/1.0"}`,
		Description: "HTTP headers as a JSON object",
	},
	{
		Name:        "sendBody",
		DisplayName: "Send Body",
		Type:        "boolean",
		Default:     false,
		Description: "Include a body in the request",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"method": {"POST", "PUT", "PATCH"},
			},
		},
	},
	{
		Name:        "body",
		DisplayName: "Request Body (JSON)",
		Type:        "textarea",
		Default:     "{}",
		Placeholder: `{"key": "value"}`,
		Description: "Message or request content. Expressions are supported.",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"sendBody": {true},
				"method":   {"POST", "PUT", "PATCH"},
			},
		},
	},
	{
		Name:        "sendBinary",
		DisplayName: "Upload Binary File (Multipart Form-Data)",
		Type:        "boolean",
		Default:     false,
		Description: "Upload a file with multipart form data",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"method": {"POST", "PUT", "PATCH"},
			},
		},
	},
	{
		Name:        "binaryUploadField",
		DisplayName: "Form-Data Field Name",
		Type:        "string",
		Default:     "file",
		Placeholder: "file",
		Description: "Multipart field name for the uploaded file",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"sendBinary": {true},
				"method":     {"POST", "PUT", "PATCH"},
			},
		},
	},
	{
		Name:        "binaryFilePath",
		DisplayName: "File Path to Upload",
		Type:        "string",
		Default:     "",
		Placeholder: "C:\\Users\\User\\photo.jpg",
		Description: "File to upload. Leave empty to use binary.data from the input.",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"sendBinary": {true},
				"method":     {"POST", "PUT", "PATCH"},
			},
		},
	},
	{
		Name:        "retryOnFail",
		DisplayName: "Retry on Failure",
		Type:        "boolean",
		Default:     false,
		Description: "Retry failed requests or server errors",
	},
	{
		Name:        "maxRetries",
		DisplayName: "Max Retries",
		Type:        "number",
		Default:     3,
		Description: "Maximum number of retries",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"retryOnFail": {true},
			},
		},
	},
	{
		Name:        "retryDelayMs",
		DisplayName: "Retry Delay (ms)",
		Type:        "number",
		Default:     1000,
		Description: "Delay between retries in milliseconds",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"retryOnFail": {true},
			},
		},
	},
	{
		Name:        "paginate",
		DisplayName: "Auto-Pagination",
		Type:        "boolean",
		Default:     false,
		Description: "Follow the next-page URL to collect all pages",
	},
	{
		Name:        "nextUrlPath",
		DisplayName: "Next Page URL Path",
		Type:        "string",
		Default:     "data.next_page_url",
		Placeholder: "data.next_page",
		Description: "JSON field that contains the next-page URL",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"paginate": {true},
			},
		},
	},
	{
		Name:        "maxPages",
		DisplayName: "Max Pages to Fetch",
		Type:        "number",
		Default:     5,
		Description: "Maximum number of pages to request. Use at most 50.",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"paginate": {true},
			},
		},
	},
}

func init() {
	for i := range Properties {
		if Properties[i].Name == "method" {
			Properties[i].Options = append(Properties[i].Options, model.PropertyOption{Name: "HEAD", Value: "HEAD"}, model.PropertyOption{Name: "OPTIONS", Value: "OPTIONS"})
		}
		if Properties[i].Name == "responseFormat" {
			Properties[i].Options = append(Properties[i].Options, model.PropertyOption{Name: "Text", Value: "text"})
		}
	}
	Properties = append(Properties,
		model.PropertyDefinition{Name: "bodyContentType", DisplayName: "Body format", Type: "options", Default: "json", Options: []model.PropertyOption{{Name: "JSON", Value: "json"}, {Name: "Raw text", Value: "raw"}, {Name: "Form URL encoded", Value: "form"}}, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"sendBody": {true}}}},
		model.PropertyDefinition{Name: "contentType", DisplayName: "Content type", Type: "string", Default: "text/plain", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"bodyContentType": {"raw"}}}},
		model.PropertyDefinition{Name: "timeoutMs", DisplayName: "Timeout (ms)", Type: "number", Default: 30000},
		model.PropertyDefinition{Name: "errorOnStatus", DisplayName: "Fail on HTTP error status", Type: "boolean", Default: false},
		model.PropertyDefinition{Name: "inputBinaryField", DisplayName: "Input binary field", Type: "string", Default: "data", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"sendBinary": {true}}}},
		model.PropertyDefinition{Name: "outputBinaryField", DisplayName: "Output binary field", Type: "string", Default: "data", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"responseFormat": {"file"}}}},
	)
}

func init() {
	Properties = append(Properties, model.PropertyDefinition{Name: "itemsPath", DisplayName: "Response item field", Type: "string", Description: "Array path in the response, such as data.items"})
}

func init() {
	Properties = append(Properties,
		model.PropertyDefinition{Name: "paginationMode", DisplayName: "Pagination mode", Type: "options", Default: "url", Options: []model.PropertyOption{{Name: "Next URL", Value: "url"}, {Name: "Offset", Value: "offset"}, {Name: "Page number", Value: "page"}, {Name: "Cursor", Value: "cursor"}}},
		model.PropertyDefinition{Name: "paginationParameter", DisplayName: "Pagination parameter", Type: "string", Default: "offset"}, model.PropertyDefinition{Name: "paginationStart", DisplayName: "Start value", Type: "number", Default: 0}, model.PropertyDefinition{Name: "paginationStep", DisplayName: "Offset step", Type: "number", Default: 100}, model.PropertyDefinition{Name: "cursorPath", DisplayName: "Response cursor path", Type: "string", Default: "data.next_cursor"}, model.PropertyDefinition{Name: "pageIntervalMs", DisplayName: "Page interval (ms)", Type: "number", Default: 20}, model.PropertyDefinition{Name: "batchSize", DisplayName: "Request batch size", Type: "number", Default: 0}, model.PropertyDefinition{Name: "batchIntervalMs", DisplayName: "Batch interval (ms)", Type: "number", Default: 0})
	for i := range Properties {
		if Properties[i].Name == "bodyContentType" || Properties[i].Name == "contentType" {
			Properties[i].DisplayOptions.Show["sendBody"] = []interface{}{true}
			Properties[i].DisplayOptions.Show["method"] = []interface{}{"POST", "PUT", "PATCH"}
		}
		var modes []interface{}
		switch Properties[i].Name {
		case "paginationMode", "pageIntervalMs":
			modes = []interface{}{"url", "offset", "page", "cursor"}
		case "nextUrlPath":
			modes = []interface{}{"url"}
		case "paginationParameter":
			modes = []interface{}{"offset", "page", "cursor"}
		case "paginationStart":
			modes = []interface{}{"offset", "page"}
		case "paginationStep":
			modes = []interface{}{"offset"}
		case "cursorPath":
			modes = []interface{}{"cursor"}
		}
		if modes != nil {
			Properties[i].DisplayOptions = &model.DisplayOptions{Show: map[string][]interface{}{"paginate": {true}, "paginationMode": modes}}
		}
	}
}
