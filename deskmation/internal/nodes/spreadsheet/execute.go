package spreadsheet

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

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
func (n *SpreadsheetNode) executeOne(ctx context.Context, execCtx *model.ExecutionContext, node *model.Node, inputItems []model.Item) ([][]model.Item, error) {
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

	filePath, err := expr.EvaluateString(rawPath, currentItem, inputItems, execCtx)
	if err != nil {
		return nil, err
	}
	filePath = strings.TrimSpace(filePath)
	sourceMode, _ := node.Parameters["sourceMode"].(string)
	if sourceMode == "binary" {
		field, _ := node.Parameters["binaryProperty"].(string)
		if field == "" {
			field = "data"
		}
		if operation == "readFromFile" {
			filePath = currentItem.Binary[field].FilePath
		} else {
			extension := ".xlsx"
			if format == "csv" {
				extension = ".csv"
			}
			filePath = filepath.Join(model.GetBinaryTempDir(), fmt.Sprintf("spreadsheet_%d%s", time.Now().UnixNano(), extension))
		}
	}
	asString, _ := node.Parameters["readAsString"].(bool)
	delimiter, _ := node.Parameters["delimiter"].(string)
	if delimiter == "" {
		delimiter = ","
	}
	encoding, _ := node.Parameters["encoding"].(string)
	rangeValue, _ := node.Parameters["range"].(string)

	if filePath == "" {
		return nil, fmt.Errorf("filePath is required")
	}

	isCSV := format == "csv" || (format != "xlsx" && strings.ToLower(filepath.Ext(filePath)) == ".csv")
	if isCSV && len([]rune(delimiter)) != 1 {
		return nil, fmt.Errorf("CSV delimiter must contain one character")
	}

	switch operation {
	case "readFromFile":
		if isCSV {
			items, err := readCSV(ctx, filePath, headerRow, []rune(delimiter)[0], asString)
			if err != nil {
				return nil, err
			}
			return [][]model.Item{items}, nil
		}
		items, err := readExcel(filePath, sheetName, headerRow, asString, rangeValue)
		if err != nil {
			return nil, err
		}
		return [][]model.Item{items}, nil

	case "writeToFile":
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return nil, fmt.Errorf("Spreadsheet operation failed: %w", err)
		}
		if isCSV {
			if err := writeCSV(ctx, filePath, inputItems, []rune(delimiter)[0], encoding); err != nil {
				return nil, err
			}
		} else {
			if err := writeExcel(ctx, filePath, sheetName, inputItems); err != nil {
				return nil, err
			}
		}
		info, err := os.Stat(filePath)
		if err != nil {
			return nil, err
		}
		if sourceMode == "binary" {
			if err := model.TrackBinaryFile(filePath); err != nil {
				return nil, err
			}
		}
		return [][]model.Item{{{
			JSON: map[string]interface{}{
				"success":     true,
				"filePath":    filePath,
				"rowsWritten": len(inputItems),
			},
			Binary: map[string]model.BinaryData{"data": {FileName: filepath.Base(filePath), FilePath: filePath, FileSize: info.Size(), Temporary: sourceMode == "binary"}},
		}}}, nil

	default:
		return nil, fmt.Errorf("Operation '%s' is not supported", operation)
	}
}

func readCSV(ctx context.Context, filePath string, headerRow int, delimiter rune, asString bool) ([]model.Item, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = delimiter
	reader.FieldsPerRecord = -1
	var headers []string
	output := []model.Item{}
	row := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		row++
		if row < headerRow {
			continue
		}
		if row == headerRow {
			headers = record
			continue
		}
		items, err := rowsToItems([][]string{headers, record}, 1, asString)
		if err != nil {
			return nil, err
		}
		output = append(output, items...)
	}
	return output, nil
}

func readExcel(filePath string, sheetName string, headerRow int, asString bool, cellRange string) ([]model.Item, error) {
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

	if cellRange != "" {
		parts := strings.Split(cellRange, ":")
		if len(parts) != 2 {
			return nil, fmt.Errorf("Range must use A1:D100 notation")
		}
		firstColumn, firstRow, err := excelize.CellNameToCoordinates(parts[0])
		if err != nil {
			return nil, err
		}
		lastColumn, lastRow, err := excelize.CellNameToCoordinates(parts[1])
		if err != nil {
			return nil, err
		}
		if firstRow > lastRow || firstColumn > lastColumn {
			return nil, fmt.Errorf("Range ends before it starts")
		}
		selected := [][]string{}
		for index := firstRow - 1; index < len(rows) && index < lastRow; index++ {
			line := []string{}
			for column := firstColumn - 1; column < lastColumn; column++ {
				value := ""
				if column < len(rows[index]) {
					value = rows[index][column]
				}
				line = append(line, value)
			}
			selected = append(selected, line)
		}
		rows = selected
		headerRow = 1
	}
	return rowsToItems(rows, headerRow, asString)
}

func rowsToItems(rows [][]string, headerRow int, asString bool) ([]model.Item, error) {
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
				if asString {
					itemJSON[colName] = cellVal
				} else {
					itemJSON[colName] = parseCellValue(cellVal)
				}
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

func writeCSV(ctx context.Context, path string, items []model.Item, delimiter rune, encoding string) error {
	return nodePkg.WriteFile(ctx, path, 0644, func(writer io.Writer) error {
		if encoding == "utf8bom" {
			if _, err := writer.Write([]byte{0xef, 0xbb, 0xbf}); err != nil {
				return err
			}
		}
		output := csv.NewWriter(writer)
		output.Comma = delimiter
		headers := collectHeaders(items)
		if err := output.Write(headers); err != nil {
			return err
		}
		for _, item := range items {
			if err := ctx.Err(); err != nil {
				return err
			}
			row := make([]string, len(headers))
			for index, key := range headers {
				if item.JSON[key] != nil {
					row[index] = fmt.Sprint(item.JSON[key])
				}
			}
			if err := output.Write(row); err != nil {
				return err
			}
		}
		output.Flush()
		return output.Error()
	})
}

func writeExcel(ctx context.Context, filePath string, sheetName string, items []model.Item) error {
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

	return nodePkg.WriteFile(ctx, filePath, 0644, func(writer io.Writer) error { return f.Write(writer) })
}

func (n *SpreadsheetNode) Execute(ctx context.Context, execCtx *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	mode, _ := current.Parameters["sourceMode"].(string)
	operation, _ := current.Parameters["operation"].(string)
	if mode != "binary" || operation != "readFromFile" || len(input) < 2 {
		return n.executeOne(ctx, execCtx, current, input)
	}
	output := []model.Item{}
	for _, item := range input {
		rows, err := n.executeOne(ctx, execCtx, current, []model.Item{item})
		if err != nil {
			return [][]model.Item{output}, err
		}
		if len(rows) > 0 {
			output = append(output, rows[0]...)
		}
	}
	return [][]model.Item{output}, nil
}
