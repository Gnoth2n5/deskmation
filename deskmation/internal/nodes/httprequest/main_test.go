package httprequest

import (
	"os"
	"testing"
)

func TestMain(tests *testing.M) {
	folder, err := os.MkdirTemp("", "deskmation-http-tests-")
	if err != nil {
		panic(err)
	}
	if err := os.Setenv("XDG_CONFIG_HOME", folder); err != nil {
		panic(err)
	}
	if err := os.Setenv("APPDATA", folder); err != nil {
		panic(err)
	}
	status := tests.Run()
	_ = os.RemoveAll(folder)
	os.Exit(status)
}
