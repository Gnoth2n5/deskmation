package model

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var BinaryUse sync.RWMutex

const OwnedBinarySuffix = ".deskmation-owned"

type BinaryOwner struct {
	Size     int64     `json:"size"`
	Modified int64     `json:"modified"`
	Created  time.Time `json:"created"`
}

func TrackBinaryFile(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(GetBinaryTempDir())
	if err != nil {
		return err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(abs))
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, parent)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("Owned files must use the application temporary directory")
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("Owned binary files must be regular files")
	}
	data, err := json.Marshal(BinaryOwner{Size: info.Size(), Modified: info.ModTime().UnixNano(), Created: time.Now().UTC()})
	if err != nil {
		return err
	}
	file, err := os.OpenFile(abs+OwnedBinarySuffix, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		os.Remove(file.Name())
		return writeErr
	}
	return closeErr
}
