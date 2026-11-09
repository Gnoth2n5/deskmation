package trigger

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"deskmation/internal/model"
	"deskmation/internal/node"
	"github.com/fsnotify/fsnotify"
)

func ignoredPath(path, root, patterns string) (bool, error) {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false, err
	}
	for _, pattern := range strings.Split(patterns, ",") {
		pattern = strings.TrimSpace(pattern)
		if pattern == "" {
			continue
		}
		baseMatch, err := filepath.Match(pattern, filepath.Base(path))
		if err != nil {
			return false, fmt.Errorf("Ignore pattern %q is not valid", pattern)
		}
		pathMatch, err := filepath.Match(pattern, filepath.ToSlash(relative))
		if err != nil {
			return false, err
		}
		if baseMatch || pathMatch {
			return true, nil
		}
	}
	return false, nil
}

func watchFolders(watcher *fsnotify.Watcher, root, start string, parameters map[string]interface{}) error {
	recursive, _ := parameters["recursive"].(bool)
	depth := node.ToInt(parameters["maxDepth"], 3)
	if depth < 0 {
		return fmt.Errorf("Watch depth must be nonnegative")
	}
	patterns, _ := parameters["ignorePatterns"].(string)
	return filepath.WalkDir(start, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		ignored, err := ignoredPath(path, root, patterns)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		level := 0
		if relative != "." {
			level = len(strings.Split(relative, string(filepath.Separator)))
		}
		if ignored || (!recursive && level > 0) || level > depth {
			return filepath.SkipDir
		}
		return watcher.Add(path)
	})
}

func watchParameters(wf *model.Workflow, nodeID string) map[string]interface{} {
	for _, current := range wf.Nodes {
		if current.ID == nodeID {
			return current.Parameters
		}
	}
	return nil
}
