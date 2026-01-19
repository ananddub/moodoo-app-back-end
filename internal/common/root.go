package common

import "os"

func RootPath() string {
	pwd, err := os.Getwd()
	for err == nil {
		if _, err := os.Stat(pwd + "/go.mod"); err == nil {
			return pwd
		}
		pwd = pwd + "/.."
	}
	panic("could not find project root")
}
