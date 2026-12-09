package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
)

func generateTextForCss(silent bool, root, relpath string, visited map[string]bool) (string, error) {
	fpath := path.Join(root, relpath)
	abs, err := filepath.Abs(fpath)
	if err != nil {
		return "", err
	}

	_, has := visited[abs]
	if has {
		return "", nil
	}

	content, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}

	visited[abs] = true

	r := regexp.MustCompile("\\@import url\\(['\\\"](.+)['\\\"]\\);\n")
	res := r.FindAllStringSubmatch(string(content), -1)
	fullText := ""
	for _, entry := range res {
		importUrl := entry[1]
		thisFileDir := path.Dir(fpath)
		text, err := generateTextForCss(silent, thisFileDir, importUrl, visited)
		if err != nil {
			return "", err
		}
		fullText += text + "\n"
	}
	r2 := regexp.MustCompile("\\@import url\\(['\\\"](.+)['\\\"]\\);\n")
	selfContent := r2.ReplaceAllString(string(content), "/* Removed import statement */\n")
	fullText += fmt.Sprintf("/* %s */\n", fpath)
	fullText += selfContent
	return fullText, nil
}

func BundleCss(silent bool) {
	content, _ := generateTextForCss(silent, "./src/goapp/website/static/css/", "index.css", make(map[string]bool))
	fmt.Print(content)
}
