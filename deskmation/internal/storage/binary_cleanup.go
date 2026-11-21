package storage

import (
	"deskmation/internal/model"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// PruneBinaryFiles deletes only unchanged files with an ownership marker.
func (s *Storage) PruneBinaryFiles(age time.Duration) (int, error) {
	if !model.BinaryUse.TryLock() {
		return 0, nil
	}
	defer model.BinaryUse.Unlock()
	referenced := map[string]bool{}
	var visit func(interface{})
	visit = func(value interface{}) {
		switch v := value.(type) {
		case string:
			if filepath.IsAbs(v) {
				if abs, err := filepath.Abs(v); err == nil {
					referenced[abs] = true
				}
			}
		case map[string]interface{}:
			for _, child := range v {
				visit(child)
			}
		case []interface{}:
			for _, child := range v {
				visit(child)
			}
		}
	}
	for _, query := range []string{"SELECT data_json FROM workflows", "SELECT data_json FROM workflow_versions", "SELECT data_json FROM executions", "SELECT data_json FROM workflow_state", "SELECT values_json FROM data_rows"} {
		rows, err := s.db.Query(query)
		if err != nil {
			return 0, err
		}
		for rows.Next() {
			var data []byte
			if err := rows.Scan(&data); err != nil {
				rows.Close()
				return 0, err
			}
			var value interface{}
			if err := json.Unmarshal(data, &value); err != nil {
				rows.Close()
				return 0, err
			}
			visit(value)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return 0, err
		}
	}
	root, err := filepath.Abs(s.binaryDir)
	if err != nil {
		return 0, err
	}
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return 0, nil
	}
	removed := 0
	err = filepath.WalkDir(root, func(marker string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), model.OwnedBinarySuffix) {
			return nil
		}
		path := strings.TrimSuffix(marker, model.OwnedBinarySuffix)
		if referenced[path] {
			return nil
		}
		markerInfo, err := os.Lstat(marker)
		if err != nil {
			return err
		}
		if !markerInfo.Mode().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(marker)
		if err != nil {
			return err
		}
		var owner model.BinaryOwner
		if err := json.Unmarshal(data, &owner); err != nil {
			return nil
		}
		if time.Since(owner.Created) < age {
			return nil
		}
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			return os.Remove(marker)
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() != owner.Size || info.ModTime().UnixNano() != owner.Modified {
			return nil
		}
		if err := os.Remove(path); err != nil {
			return err
		}
		if err := os.Remove(marker); err != nil {
			return err
		}
		removed++
		return nil
	})
	return removed, err
}
