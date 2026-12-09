package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

func transformCssText(filepath, content string) string {
	svgUrlLinkRegexp := regexp.MustCompile(`url\(['"].*\.svg['"]\)`)
	return svgUrlLinkRegexp.ReplaceAllStringFunc(content, func(x string) string {
		svgPath := regexp.MustCompile(`['"](.+)['"]`).FindAllStringSubmatch(x, 1)[0][1]
		svgPathContentFile := path.Join(path.Dir(filepath), svgPath)
		svgPathContent, err := os.ReadFile(svgPathContentFile)
		if err != nil {
			panic(err)
		}
		oneline := url.PathEscape(string(svgPathContent))
		dataUrl := fmt.Sprintf("'data:image/svg+xml,%s'", oneline)
		return regexp.MustCompile(`['"].+['"]`).ReplaceAllString(x, dataUrl)
	})
}

func walkAndGenerateCssText(root, relpath string, visited map[string]bool) (string, error) {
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

	r := regexp.MustCompile(`\@import url\(['"](.+)['"]\);` + "\n")
	res := r.FindAllStringSubmatch(string(content), -1)
	fullText := ""
	for _, entry := range res {
		importUrl := entry[1]
		thisFileDir := path.Dir(fpath)
		text, err := walkAndGenerateCssText(thisFileDir, importUrl, visited)
		if err != nil {
			return "", err
		}
		fullText += text + "\n"
	}
	r2 := regexp.MustCompile(`\@import url\(['"](.+)['"]\);` + "\n")
	selfContent := r2.ReplaceAllString(string(content), "/* Removed import statement */\n")
	fullText += fmt.Sprintf("/* %s */\n", fpath)
	fullText += transformCssText(fpath, selfContent)
	return fullText, nil
}

func BundleCss() {
	content, err := walkAndGenerateCssText("./src/goapp/website/static/css/", "index.css", make(map[string]bool))
	if err != nil {
		log.Fatal(err)
		return
	}
	err = os.WriteFile("./src/goapp/website/static/css/index.bundle.css", []byte(content), 0644)
	if err != nil {
		log.Fatal(err)
		return
	}

}

func walkAndGenerateJsText(root, relpath string, visited map[string]bool) (string, error) {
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

	r := regexp.MustCompile(`import .+ from ['"](.+)['"];` + "\n")
	res := r.FindAllStringSubmatch(string(content), -1)
	fullText := ""
	for _, entry := range res {
		importUrl := entry[1]
		if strings.Contains(importUrl, "/vendor/") {
			continue
		}
		thisFileDir := path.Dir(fpath)
		text, err := walkAndGenerateJsText(thisFileDir, importUrl, visited)
		if err != nil {
			return "", err
		}
		fullText += text + "\n"
	}
	r2 := regexp.MustCompile(`import .+ from ['"](.+)['"];` + "\n")
	selfContent := r2.ReplaceAllStringFunc(string(content), func(x string) string {
		if strings.Contains(x, "/vendor/") {
			return x
		}
		return "// Removed import statement\n"
	})
	fullText += fmt.Sprintf("/* %s */\n", fpath)
	fullText += transformJsText(selfContent)
	return fullText, nil
}

func transformJsText(fileContents string) string {
	r := regexp.MustCompile(`export default .+\n`)
	return r.ReplaceAllString(fileContents, "")
}

func BundleJs() {
	content, err := walkAndGenerateJsText("./src/goapp/website/components/", "index.js", make(map[string]bool))
	if err != nil {
		log.Fatal(err)
		return
	}
	err = os.WriteFile("./src/goapp/website/static/js/index.bundle.js", []byte(content), 0644)
	if err != nil {
		log.Fatal(err)
	}
	err = copyJsVendorPackages()
	if err != nil {
		log.Fatal(err)
	}
}

func copyJsVendorPackages() error {
	vendorSource := "./src/goapp/website/components/vendor/"
	vendorTarget := "./src/goapp/website/static/js/vendor/"
	err := os.MkdirAll(vendorTarget, 0755)
	if err != nil {
		return err
	}

	err = copyFile(path.Join(vendorSource, "htm.mjs"), path.Join(vendorTarget, "htm.mjs"))
	if err != nil {
		return err
	}

	return copyFile(path.Join(vendorSource, "preact.mjs"), path.Join(vendorTarget, "preact.mjs"))
}

func BundleWeb() {
	BundleCss()
	BundleJs()
}
