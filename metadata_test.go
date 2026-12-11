// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestRecipe(t *testing.T) {
	root := fstest.MapFS{
		"packages/test/test.nuspec": {Data: []byte(`<package xmlns="http://schemas.microsoft.com/packaging/2015/06/nuspec.xsd">
  <metadata>
    <id>test</id><version>1.2</version>
    <description>&lt;script&gt;alert(1)&lt;/script&gt;</description>
    <projectUrl>https://example.com</projectUrl>
    <dependencies><group targetFramework="net8.0"><dependency id="dep" version="1"/></group></dependencies>
  </metadata>
  <files><file src="tools/*" target="tools"/></files>
</package>`)},
		"packages/test/tools/chocolateyInstall.ps1": {Data: []byte(`$url = 'https://github.com/example/test/releases/download/v1.2/test.zip'
$checksum = 'abc'
`)},
	}
	files, err := generate(root, fstest.MapFS{}, templates, testSite())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := files["packages/test/index.html"]; !ok {
		t.Fatal("missing stable package page")
	}
	for name, content := range files {
		if !strings.HasSuffix(name, ".html") {
			continue
		}
		for _, want := range []string{
			`href="https://github.com/arran4/chocolatey-site-action"`,
			`href="https://github.com/arran4/chocolatey-site-action#quick-start"`,
			`href="https://github.com/example/packages/tree/abc"`,
		} {
			if !strings.Contains(string(content), want) {
				t.Errorf("%s: missing footer link %s", name, want)
			}
		}
	}
	page := string(files["packages/test/1.2/index.html"])
	for _, want := range []string{"Dependency (net8.0)", "Script literal $checksum", "Declared package files", "https://github.com/example/test"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(page, "<script>alert(1)</script>") {
		t.Fatal("unsafe render")
	}
}

func TestMalformedNuspec(t *testing.T) {
	root := fstest.MapFS{"test.nuspec": {Data: []byte("<package>")}}
	if _, err := generate(root, fstest.MapFS{}, templates, testSite()); err == nil {
		t.Fatal("malformed nuspec was silently ignored")
	}
}
