package config

import (
	"os"
	"strings"
)

// Example configuration file (inspired by sshd):
//
// # This is a comment
// Value1 yes
// Value2 123
// Value3 a longer description of the value
// #DisabledValue but used as suggestion of

func ReadConfig() (map[string]string, error) {
	contents, err := os.ReadFile("ffs.conf")
	if err != nil {
		return nil, err
	}

	s := string(contents)
	l := strings.Lines(s)
	res := make(map[string]string)
	for line := range l {
		for strings.HasPrefix(" ") {
			line = line[1:]
		}

		if strings.HasPrefix("#") {
			continue
		}
		idx := strings.Index(line, " ")
		if idx == -1 {
			// TODO: Failed to read
			continue
		}
		key := line[:idx]
		value := line[idx+1:]
		if len(value) == 0 {
			// TODO: Failed to read
			continue
		}
		res[key] = value
	}
	return res, nil
}
