package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"deskmation/internal/model"
	"deskmation/internal/nodes"
)

var check = flag.Bool("check", false, "Check generated catalogs without writing files")

func main() {
	flag.Parse()
	path := "../packages/frontend/@n8n/i18n/src/locales/deskmation.en.json"
	catalog := map[string]string{}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &catalog); err != nil {
			panic(err)
		}
	}
	prefixes := []string{"nodes."}
	for _, credential := range model.CredentialTypes() {
		prefixes = append(prefixes, "credentials."+credential.Type+".")
	}
	for key := range catalog {
		for _, prefix := range prefixes {
			if strings.HasPrefix(key, prefix) {
				delete(catalog, key)
				break
			}
		}
	}
	descriptors := nodes.DefaultRegistry().ListDescriptors()
	sort.Slice(descriptors, func(i, j int) bool { return descriptors[i].Type < descriptors[j].Type })
	var properties func(string, []model.PropertyDefinition)
	properties = func(prefix string, fields []model.PropertyDefinition) {
		for _, field := range fields {
			key := prefix + "." + field.Name
			catalog[key+".label"] = field.DisplayName
			if field.Description != "" {
				catalog[key+".description"] = field.Description
			}
			if field.Placeholder != "" {
				catalog[key+".placeholder"] = field.Placeholder
			}
			for _, option := range field.Options {
				value, _ := json.Marshal(option.Value)
				catalog[key+".options."+string(value)] = option.Name
			}
			properties(key, field.Properties)
		}
	}
	for _, descriptor := range descriptors {
		key := "nodes." + descriptor.Type
		catalog[key+".name"] = descriptor.Name
		catalog[key+".description"] = descriptor.Description
		for index, label := range descriptor.Inputs {
			catalog[key+".inputs."+fmt.Sprint(index)] = label
		}
		properties(key, descriptor.Properties)
	}
	for _, credential := range model.CredentialTypes() {
		key := "credentials." + credential.Type
		catalog[key+".name"] = credential.DisplayName
		properties(key, credential.Properties)
	}
	writeJSON(path, catalog)
	writeJSON("frontend/src/generated/nodeCatalog.json", descriptors)
	writeJSON("frontend/src/generated/credentialTypes.json", model.CredentialTypes())
}

func writeJSON(path string, value interface{}) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		panic(err)
	}
	if *check {
		existing, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		var actual, expected interface{}
		if err := json.Unmarshal(existing, &actual); err != nil {
			panic(err)
		}
		if err := json.Unmarshal(data, &expected); err != nil {
			panic(err)
		}
		if !reflect.DeepEqual(actual, expected) {
			panic("Catalog is stale: " + path + ". Run go run ./scripts/catalog")
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		panic(err)
	}
}
