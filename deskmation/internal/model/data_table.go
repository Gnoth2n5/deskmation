package model

type DataColumn struct {
	Name string `json:"name"`
	Type string `json:"type"`
}
type DataTable struct {
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Columns []DataColumn `json:"columns"`
}
type DataRow struct {
	ID     string                 `json:"id"`
	Values map[string]interface{} `json:"values"`
}
type DataTableRequest struct {
	TableID   string                 `json:"tableId"`
	Operation string                 `json:"operation"`
	RowID     string                 `json:"rowId"`
	Values    map[string]interface{} `json:"values"`
	Filter    map[string]interface{} `json:"filter"`
	Limit     int                    `json:"limit"`
}
