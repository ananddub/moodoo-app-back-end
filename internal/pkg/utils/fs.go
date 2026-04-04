package utils

import (
	"os"
	"path/filepath"
)

func RootPath() string {
	pwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(pwd, "go.mod")); err == nil {
			return pwd
		}
		parent := filepath.Dir(pwd)
		if parent == pwd {
			break
		}
		pwd = parent
	}
	panic("could not find project root")
}
