package extractpdf

import (
	"bytes"
	"context"
	"deskmation/internal/expr"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const workerFlag = "--deskmation-pdf-worker"

func init() { node.Register(&ExtractPDFNode{}) }

type ExtractPDFNode struct{}

func (*ExtractPDFNode) Descriptor() node.NodeDescriptor {
	return node.NodeDescriptor{Type: "deskmation.extractPdf", Name: "Extract PDF", Category: "action", Icon: "FileText", Description: "Extract the text layer from a PDF. Scanned pages need OCR.", Outputs: []string{"main"}, Properties: []model.PropertyDefinition{
		{Name: "sourceMode", DisplayName: "Source", Type: "options", Default: "binary", Options: []model.PropertyOption{{Name: "Binary input", Value: "binary"}, {Name: "File path", Value: "path"}}},
		{Name: "binaryProperty", DisplayName: "Input binary field", Type: "string", Default: "data", DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"sourceMode": {"binary"}}}},
		{Name: "filePath", DisplayName: "PDF file path", Type: "string", Required: true, DisplayOptions: &model.DisplayOptions{Show: map[string][]interface{}{"sourceMode": {"path"}}}},
		{Name: "startPage", DisplayName: "First page", Type: "number", Default: 1},
		{Name: "endPage", DisplayName: "Last page", Type: "number", Default: 0, Description: "Use 0 to read through the last page"},
	}}
}

type Request struct {
	Path  string
	Start int
	End   int
}
type Page struct {
	Number int    `json:"page"`
	Text   string `json:"text"`
}
type Response struct {
	Pages []Page `json:"pages"`
	Total int    `json:"pageCount"`
	Error string `json:"error,omitempty"`
}

func (*ExtractPDFNode) Execute(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	items := input
	if len(items) == 0 {
		items = []model.Item{{JSON: map[string]interface{}{}}}
	}
	result := []model.Item{}
	for _, item := range items {
		path, _ := current.Parameters["filePath"].(string)
		mode, _ := current.Parameters["sourceMode"].(string)
		if mode == "path" {
			var err error
			path, err = expr.EvaluateString(path, item, items, execution)
			if err != nil {
				return nil, err
			}
		} else {
			field, _ := current.Parameters["binaryProperty"].(string)
			if field == "" {
				field = "data"
			}
			path = item.Binary[field].FilePath
		}
		if path == "" {
			return nil, fmt.Errorf("Select a PDF file or connect binary input")
		}
		request := Request{Path: path, Start: node.ToInt(current.Parameters["startPage"], 1), End: node.ToInt(current.Parameters["endPage"], 0)}
		response, err := extract(ctx, request)
		if err != nil {
			return nil, err
		}
		text := bytes.Buffer{}
		for _, page := range response.Pages {
			text.WriteString(page.Text)
			text.WriteByte('\n')
		}
		data := model.Item{JSON: map[string]interface{}{"text": text.String(), "pages": response.Pages, "pageCount": response.Total, "hasText": len(bytes.TrimSpace(text.Bytes())) > 0, "fileName": filepath.Base(path)}, Binary: item.Binary}
		result = append(result, data)
	}
	return [][]model.Item{result}, nil
}

type boundedOutput struct{ bytes.Buffer }

func (b *boundedOutput) Write(data []byte) (int, error) {
	if len(data) > 16<<20-b.Len() {
		return 0, fmt.Errorf("PDF output exceeds the 16 MiB limit")
	}
	return b.Buffer.Write(data)
}
func extract(ctx context.Context, request Request) (Response, error) {
	var response Response
	executable, err := os.Executable()
	if err != nil {
		return response, err
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return response, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, executable, workerFlag)
	hideWorkerWindow(command)
	output := &boundedOutput{}
	command.Stdout = output
	command.Stderr = io.Discard
	command.Stdin = bytes.NewReader(payload)
	command.WaitDelay = time.Second
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return response, ctx.Err()
		}
		return response, fmt.Errorf("The PDF worker could not finish: %w", err)
	}
	if err := json.Unmarshal(output.Bytes(), &response); err != nil {
		return response, fmt.Errorf("The PDF worker returned invalid data: %w", err)
	}
	if response.Error != "" {
		return response, fmt.Errorf("%s", response.Error)
	}
	return response, nil
}
