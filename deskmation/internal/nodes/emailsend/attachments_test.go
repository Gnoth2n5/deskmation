package emailsend

import (
	"testing"

	"deskmation/internal/model"
	"deskmation/internal/node"
)

func TestAttachmentSourcesKeepLegacyAndSelectedRows(t *testing.T) {
	item := model.Item{JSON: map[string]interface{}{"path": "/test/report.pdf"}, Binary: map[string]model.BinaryData{"image": {FilePath: "/test/image.png"}}}
	current := &model.Node{Parameters: map[string]interface{}{"attachmentPath": "{{ $json.path }}", "binaryProperties": "image"}}
	attachments, err := resolveAttachments(current, item, []model.Item{item}, nil)
	if err != nil || len(attachments) != 2 || attachments[0].FilePath != "/test/report.pdf" || attachments[1].FilePath != "/test/image.png" {
		t.Fatalf("Legacy sources must both remain active: %+v, %v", attachments, err)
	}
	current.Parameters["attachmentPath"] = "{{ missingValue() }}"
	current.Parameters["attachments"] = []interface{}{map[string]interface{}{"source": "binary", "binaryProperty": "image", "filePath": "{{ missingValue() }}"}}
	attachments, err = resolveAttachments(current, item, []model.Item{item}, nil)
	if err != nil || len(attachments) != 1 || attachments[0].FilePath != "/test/image.png" {
		t.Fatalf("Selected rows must ignore inactive sources: %+v, %v", attachments, err)
	}
	current.Parameters["attachments"] = []interface{}{}
	attachments, err = resolveAttachments(current, item, []model.Item{item}, nil)
	if err != nil || len(attachments) != 0 {
		t.Fatal("An empty selected list must remove attachments")
	}
}

func TestUnrelatedPathsKeepLegacyAttachments(t *testing.T) {
	parameters, err := node.PrepareParameters(Properties, map[string]interface{}{"to": "test@example.com", "subject": "Test", "body": "Test", "filePath": "/unrelated.txt", "attachmentPath": "/saved.pdf"}, false)
	if err != nil {
		t.Fatal(err)
	}
	attachments, err := resolveAttachments(&model.Node{Parameters: parameters}, model.Item{}, nil, nil)
	if err != nil || len(attachments) != 1 || attachments[0].FilePath != "/saved.pdf" {
		t.Fatalf("Unrelated fields must not change attachments: %+v, %v", attachments, err)
	}
}
