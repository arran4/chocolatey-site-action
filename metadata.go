// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

const kind = "Chocolatey"

type dep struct {
	ID      string `xml:"id,attr"`
	Version string `xml:"version,attr"`
}

type nuspec struct {
	Metadata struct {
		ID               string `xml:"id"`
		Version          string `xml:"version"`
		Title            string `xml:"title"`
		Authors          string `xml:"authors"`
		Description      string `xml:"description"`
		Summary          string `xml:"summary"`
		ProjectURL       string `xml:"projectUrl"`
		PackageSourceURL string `xml:"packageSourceUrl"`
		ProjectSourceURL string `xml:"projectSourceUrl"`
		LicenseURL       string `xml:"licenseUrl"`
		License          struct {
			Type string `xml:"type,attr"`
			Text string `xml:",chardata"`
		} `xml:"license"`
		Tags         string `xml:"tags"`
		ReleaseNotes string `xml:"releaseNotes"`
		Dependencies []dep  `xml:"dependencies>dependency"`
		Groups       []struct {
			Target       string `xml:"targetFramework,attr"`
			Dependencies []dep  `xml:"dependency"`
		} `xml:"dependencies>group"`
	} `xml:"metadata"`
	Files []struct {
		Src    string `xml:"src,attr"`
		Target string `xml:"target,attr"`
	} `xml:"files>file"`
}

var literals = regexp.MustCompile(`(?im)^\s*\$(url(?:64|32|arm64)?|checksum(?:64|32|arm64)?|checksumtype(?:64|32|arm64)?)\s*=\s*['"]([^'"\r\n]+)['"]`)

func setup(s Site) string {
	return "# Install Chocolatey and Git first.\ngit clone " + quotePS(s.Clone)
}

func load(root, _ fs.FS, s Site) ([]Package, error) {
	var out []Package
	err := walk(root, func(n string) bool { return strings.EqualFold(path.Ext(n), ".nuspec") }, func(recipe string) error {
		b, err := fs.ReadFile(root, recipe)
		if err != nil {
			return err
		}
		var n nuspec
		if err := xml.Unmarshal(b, &n); err != nil {
			return fmt.Errorf("%s: %w", recipe, err)
		}
		m := n.Metadata
		dir := path.Dir(recipe)
		p := Package{
			Name: m.ID, Version: m.Version, Description: m.Description, Homepage: m.ProjectURL,
			Source: m.ProjectSourceURL, Recipe: recipe, Directory: dir,
		}
		if p.Description == "" {
			p.Description = m.Summary
		}
		p.Install = "git clone " + quotePS(s.Clone) + "\ncd " + quotePS(path.Join(path.Base(s.Repository), dir)) + "\n# Review the nuspec and tools scripts in elevated PowerShell.\nchoco pack " + quotePS(path.Base(recipe)) + "\nchoco install " + quotePS(p.Name) + " --source . --yes"
		p.Update = "git pull --ff-only\nchoco pack " + quotePS(path.Base(recipe)) + "\nchoco upgrade " + quotePS(p.Name) + " --source . --yes"
		p.Remove = "choco uninstall " + quotePS(p.Name)
		for _, f := range []Field{{"Title", m.Title}, {"Authors", m.Authors}, {"License", m.License.Text}, {"License URL", m.LicenseURL}, {"Package source URL", m.PackageSourceURL}, {"Tags", m.Tags}, {"Release notes", m.ReleaseNotes}} {
			add(&p, f.Label, f.Value)
		}
		for _, d := range m.Dependencies {
			add(&p, "Dependency", strings.TrimSpace(d.ID+" "+d.Version))
		}
		for _, g := range m.Groups {
			for _, d := range g.Dependencies {
				add(&p, "Dependency ("+g.Target+")", strings.TrimSpace(d.ID+" "+d.Version))
			}
		}
		for _, f := range n.Files {
			add(&p, "Declared package files", f.Src+" → "+f.Target)
		}
		script := path.Join(dir, "tools", "chocolateyInstall.ps1")
		info, err := fs.Stat(root, script)
		if err == nil && info.Mode().IsRegular() {
			b, err := fs.ReadFile(root, script)
			if err != nil {
				return err
			}
			for _, m := range literals.FindAllStringSubmatch(string(b), -1) {
				if strings.Contains(m[2], "$") {
					continue
				}
				add(&p, "Script literal $"+m[1], m[2])
				if p.Source == "" && strings.HasPrefix(strings.ToLower(m[1]), "url") {
					p.Source = upstream(m[2])
				}
			}
		} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		out = append(out, p)
		return nil
	})
	return out, err
}
