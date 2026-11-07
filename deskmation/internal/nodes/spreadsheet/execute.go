package spreadsheet

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"deskmation/internal/expr"
	"deskmation/internal/model"
	nodePkg "deskmation/internal/node"
	"github.com/xuri/excelize/v2"
)

func parseCellValue(s string) interface{} {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return ""
	}
	if f, err := strconv.ParseFloat(trimmed, 64); err == nil {
		if float64(int64(f)) == f {
			return int64(f)
		}
		return f
	}
	if b, err := strconv.ParseBool(trimmed); err == nil {
		return b
	}
	return s
}

// Execute thực hiện đọc hoặc ghi tệp Excel/CSV
func (n *SpreadsheetNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
	operation, _ := node.Parameters["operation"].(string)
	rawPath, _ := node.Parameters["filePath"].(string)
	format, _ := node.Parameters["fileFormat"].(string)
	sheetName, _ := node.Parameters["sheetName"].(string)
	if sheetName == "" {
		sheetName = "Sheet1"
	}
	headerRow := nodePkg.ToInt(node.Parameters["headerRow"], 1)
	if headerRow < 1 {
		headerRow = 1
	}

	var currentItem model.Item
	if len(inputItems) > 0 {
		currentItem = inputItems[0]
	}

	filePath, _ := expr.EvaluateString(rawPath, currentItem, inputItems, execCtx)
	filePath = strings.TrimSpace(filePath)
	if filePath == "" {
		return nil, fmt.Errorf("filePath is required")
	}

	isCSV := format == "csv" || (format != "xlsx" && strings.ToLower(filepath.Ext(filePath)) == ".csv")

	switch operation {
	case "readFromFile":
		if isCSV {
			items, err := readCSV(filePath, headerRow)
			if err != nil {
				return nil, err
			}
			return [][]model.Item{items}, nil
		}
		items, err := readExcel(filePath, sheetName, headerRow)
		if err != nil {
			return nil, err
		}
		return [][]model.Item{items}, nil

	case "writeToFile":
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return nil, fmt.Errorf("Spreadsheet operation failed: %w", err)
		}
		if isCSV {
			if err := writeCSV(filePath, inputItems); err != nil {
				return nil, err
			}
		} else {
			if err := writeExcel(filePath, sheetName, inputItems); err != nil {
				return nil, err
			}
		}
		return [][]model.Item{{{
			JSON: map[string]interface{}{
				"success":     true,
				"filePath":    filePath,
				"rowsWritten": len(inputItems),
			},
		}}}, nil

	default:
		return nil, fmt.Errorf("Operation '%s' is not supported", operation)
	}
}

func readCSV(filePath string, headerRow int) ([]model.Item, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("Spreadsheet operation failed: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1 // Allow variable columns
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("Spreadsheet operation failed: %w", err)
	}

	return rowsToItems(records, headerRow)
}

func readExcel(filePath string, sheetName string, headerRow int) ([]model.Item, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("Spreadsheet operation failed: %w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("Spreadsheet operation failed")
	}

	targetSheet := sheetName
	sheetFound := false
	for _, s := range sheets {
		if s == sheetName {
			sheetFound = true
			break
		}
	}
	if !sheetFound {
		targetSheet = sheets[0]
	}

	rows, err := f.GetRows(targetSheet)
	if err != nil {
		return nil, fmt.Errorf("Spreadsheet operation failed: %s %w", targetSheet, err)
	}

	return rowsToItems(rows, headerRow)
}

func rowsToItems(rows [][]string, headerRow int) ([]model.Item, error) {
	headerIdx := headerRow - 1
	if headerIdx < 0 || headerIdx >= len(rows) {
		return []model.Item{}, nil
	}

	headers := rows[headerIdx]
	cleanHeaders := make([]string, len(headers))
	for i, h := range headers {
		cleanHeaders[i] = strings.TrimSpace(strings.TrimPrefix(h, "\ufeff"))
		if cleanHeaders[i] == "" {
			cleanHeaders[i] = fmt.Sprintf("column_%d", i+1)
		}
	}

	var output []model.Item
	for rIdx := headerIdx + 1; rIdx < len(rows); rIdx++ {
		row := rows[rIdx]
		if len(row) == 0 {
			continue
		}
		itemJSON := make(map[string]interface{})
		hasData := false
		for cIdx, colName := range cleanHeaders {
			if cIdx < len(row) {
				cellVal := row[cIdx]
				if cellVal != "" {
					hasData = true
				}
				itemJSON[colName] = parseCellValue(cellVal)
			} else {
				itemJSON[colName] = ""
			}
		}
		if hasData {
			output = append(output, model.Item{JSON: itemJSON})
		}
	}

	return output, nil
}

func collectHeaders(items []model.Item) []string {
	headerMap := make(map[string]bool)
	var headers []string
	for _, item := range items {
		for k := range item.JSON {
			if !headerMap[k] {
				headerMap[k] = true
				headers = append(headers, k)
			}
		}
	}
	sort.Strings(headers)
	return headers
}

func writeCSV(filePath string, items []model.Item) error {
	f, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("Spreadsheet operation failed: %w", err)
	}
	defer f.Close()

	w := csv.NewWriter(f)

	headers := collectHeaders(items)
	if err := w.Write(headers); err != nil {
		return err
	}

	for _, item := range items {
		row := make([]string, len(headers))
		for i, h := range headers {
			if v, ok := item.JSON[h]; ok && v != nil {
				row[i] = fmt.Sprintf("%v", v)
			} else {
				row[i] = ""
			}
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}

	w.Flush()
	return w.Error()
}

func writeExcel(filePath string, sheetName string, items []model.Item) error {
	f := excelize.NewFile()
	defer f.Close()

	sheet := sheetName
	if sheet == "" {
		sheet = "Sheet1"
	}
	f.SetSheetName("Sheet1", sheet)

	headers := collectHeaders(items)

	// Write header row
	for colIdx, h := range headers {
		cell, err := excelize.CoordinatesToCellName(colIdx+1, 1)
		if err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}

	// Write data rows
	for rowIdx, item := range items {
		for colIdx, h := range headers {
			cell, err := excelize.CoordinatesToCellName(colIdx+1, rowIdx+2)
			if err != nil {
				return err
			}
			if v, ok := item.JSON[h]; ok && v != nil {
				if err := f.SetCellValue(sheet, cell, v); err != nil {
					return err
				}
			}
		}
	}

	return f.SaveAs(filePath)
}
