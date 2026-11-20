package extractpdf

import (
	"bytes"
	"context"
	"deskmation/internal/model"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if RunWorker() {
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func fixturePDF(t *testing.T) string {
	t.Helper()
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 400] /Resources << /Font << /F1 7 0 R >> >> /Contents 5 0 R >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 400] /Resources << /Font << /F1 7 0 R >> >> /Contents 6 0 R >>"}
	for _, text := range []string{"Hello workflow", "Second page"} {
		content := "BT /F1 12 Tf 20 200 Td (" + text + ") Tj ET"
		objects = append(objects, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))
	}
	objects = append(objects, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	var buffer bytes.Buffer
	buffer.WriteString("%PDF-1.4\n")
	offsets := []int{0}
	for index, object := range objects {
		offsets = append(offsets, buffer.Len())
		fmt.Fprintf(&buffer, "%d 0 obj\n%s\nendobj\n", index+1, object)
	}
	start := buffer.Len()
	fmt.Fprintf(&buffer, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, offset := range offsets[1:] {
		fmt.Fprintf(&buffer, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buffer, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), start)
	path := filepath.Join(t.TempDir(), "sample.pdf")
	if err := os.WriteFile(path, buffer.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestPDFWorkerExtractsTextAndPageRange(t *testing.T) {
	path := fixturePDF(t)
	response, err := extract(context.Background(), Request{Path: path, Start: 2, End: 2})
	if err != nil || response.Total != 2 || len(response.Pages) != 1 || !strings.Contains(response.Pages[0].Text, "Second page") {
		t.Fatalf("PDF extraction failed: %+v, %v", response, err)
	}
	result, err := (&ExtractPDFNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"sourceMode": "binary"}}, []model.Item{{JSON: map[string]interface{}{}, Binary: map[string]model.BinaryData{"data": {FilePath: path}}}})
	if err != nil || len(result[0]) != 1 || result[0][0].JSON["hasText"] != true {
		t.Fatalf("Binary PDF extraction failed: %+v, %v", result, err)
	}
}
func TestPDFWorkerRejectsInvalidInputAndCancellation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.pdf")
	if err := os.WriteFile(path, []byte("invalid PDF"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := extract(context.Background(), Request{Path: path, Start: 1}); err == nil {
		t.Fatal("Invalid PDF data must return an error")
	}
	if _, err := extract(context.Background(), Request{Path: fixturePDF(t), Start: 3}); err == nil {
		t.Fatal("Invalid page ranges must return an error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := extract(ctx, Request{Path: path, Start: 1}); err == nil {
		t.Fatal("Cancelled extraction must stop")
	}
}
