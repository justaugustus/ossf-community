/*
Copyright 2026 The OpenSSF Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNonExistentDirIsCreated(t *testing.T) {
	dir := t.TempDir() + "/nonexistent"
	err := createDirIfNotExists(dir)
	if err != nil {
		t.Fatalf("Received error creating dir: %v", err)
	}
	if !pathExists(dir) {
		t.Fatalf("%s should exist", dir)
	}
}

func TestExistentDirNotCreated(t *testing.T) {
	dir := "./testdata"
	err := createDirIfNotExists(dir)
	if err != nil {
		t.Fatalf("Received error creating dir: %v", err)
	}
}

func TestGetExistingData(t *testing.T) {
	cases := []struct {
		path      string
		expected  string
		expectErr bool
	}{
		{
			path:      "./testdata/custom_content.md",
			expected:  "FOO BAR BAZ",
			expectErr: false,
		},
		{
			path:      "./testdata/no_custom_content.md",
			expected:  "",
			expectErr: false,
		},
		{
			path:      "./testdata/foo.md",
			expected:  "",
			expectErr: true,
		},
	}

	for _, c := range cases {
		content, err := getExistingContent(c.path, "markdown")
		if err != nil && !c.expectErr {
			t.Fatalf("Received unexpected error for %s: %v", c.path, err)
		}
		if err == nil && c.expectErr {
			t.Fatalf("Expected error for %s but received none", c.path)
		}
		if content != c.expected {
			t.Fatalf("Expected %q but received %q", c.expected, content)
		}
	}
}

func TestWriteTemplate(t *testing.T) {
	baseGeneratorDir = "generated"
	templateDir = "../../generator"

	customContent := `
<!-- BEGIN CUSTOM CONTENT -->
Example
custom
content!

<!-- END CUSTOM CONTENT -->
`

	cases := []struct {
		templatePath string
		outputPath   string
		data         map[string]string
		expectErr    bool
		fileFormat   string
		expected     string
	}{
		{
			templatePath: "./testdata/non_existent_template.tmpl",
			expectErr:    true,
			fileFormat:   "markdown",
		},
		{
			templatePath: "./testdata/example.tmpl",
			outputPath:   t.TempDir() + "/non_existing_path.md",
			expectErr:    false,
			fileFormat:   "markdown",
			data:         map[string]string{"Message": "Hello!"},
			expected:     "Hello!",
		},
		{
			templatePath: "./testdata/example.tmpl",
			outputPath:   "./testdata/example.md",
			expectErr:    false,
			fileFormat:   "markdown",
			data:         map[string]string{"Message": "Hello!"},
			expected:     customContent,
		},
	}

	for _, c := range cases {
		err := writeTemplate(c.templatePath, c.outputPath, c.fileFormat, c.data)
		if err != nil && !c.expectErr {
			t.Fatalf("Received unexpected error for %s: %v", c.templatePath, err)
		}
		if c.expectErr {
			if err == nil {
				t.Fatalf("Expected error for %s but received none", c.templatePath)
			}
			continue
		}
		content, err := os.ReadFile(c.outputPath)
		if err != nil {
			t.Fatalf("%s should exist", c.outputPath)
		}
		if !strings.Contains(string(content), c.expected) {
			t.Fatalf("%q was not found in %s", c.expected, c.outputPath)
		}
	}
}

func TestGroupDirName(t *testing.T) {
	cases := []struct {
		name     string
		prefix   string
		expected string
	}{
		{"Foo Bar", "sig", "sig-foo-bar"},
		{"Foo Bar", "wg", "wg-foo-bar"},
		{"Foo Bar", "project", "project-foo-bar"},
		{"Foo Bar", "committee", "committee-foo-bar"},
	}
	for _, c := range cases {
		group := Group{Name: c.name}
		if group.DirName(c.prefix) != c.expected {
			t.Fatalf("DirName(%s) for %s: expected %s, got %s", c.prefix, c.name, c.expected, group.DirName(c.prefix))
		}
	}
}

func TestCreateGroupReadmes(t *testing.T) {
	baseGeneratorDir = "generated"
	templateDir = "../../generator"

	for _, tc := range []struct {
		prefix string
		names  []string
	}{
		{"wg", []string{"Foo", "Bar"}},
		{"project", []string{"Baz"}},
		{"sig", []string{"Qux"}},
		{"committee", []string{"Quux"}},
	} {
		groups := []Group{}
		for _, n := range tc.names {
			g := Group{Name: n}
			g.Dir = g.DirName(tc.prefix)
			groups = append(groups, g)
		}

		err := createGroupReadme(groups, tc.prefix)
		if err != nil {
			t.Fatal(err)
		}

		for _, group := range groups {
			path := filepath.Join(baseGeneratorDir, group.DirName(tc.prefix), "README.md")
			if !pathExists(path) {
				t.Fatalf("%s should exist", path)
			}
		}
	}
}

func TestFullGeneration(t *testing.T) {
	baseGeneratorDir = "generated"
	templateDir = "../../generator"

	data, err := os.ReadFile("testdata/groups.yaml")
	if err != nil {
		t.Fatalf("Error reading testdata/groups.yaml: %v", err)
	}
	err = os.WriteFile("generated/groups.yaml", data, 0644)
	if err != nil {
		t.Fatalf("Error writing generated/groups.yaml: %v", err)
	}

	main()

	expectedDirs := []string{"wg-foo", "project-bar", "sig-baz", "committee-qux"}
	for _, ed := range expectedDirs {
		path := filepath.Join(baseGeneratorDir, ed, "README.md")
		if !pathExists(path) {
			t.Fatalf("%s should exist", path)
		}
	}

	listPath := filepath.Join(baseGeneratorDir, "group-list.md")
	if !pathExists(listPath) {
		t.Fatalf("group-list.md should exist")
	}
}

func TestValidateLifecycleStage(t *testing.T) {
	valid := []string{"", "sandbox", "incubating", "graduated", "archived"}
	for _, stage := range valid {
		ctx := Context{
			WorkingGroups: []Group{{
				Dir:            "wg-test",
				Name:           "Test",
				Label:          "test",
				LifecycleStage: stage,
				Leadership:     LeadershipGroup{},
			}},
		}
		errs := ctx.Validate()
		for _, err := range errs {
			if strings.Contains(err.Error(), "lifecycle_stage") {
				t.Fatalf("Unexpected lifecycle_stage error for %q: %v", stage, err)
			}
		}
	}

	ctx := Context{
		WorkingGroups: []Group{{
			Dir:            "wg-test",
			Name:           "Test",
			Label:          "test",
			LifecycleStage: "invalid",
			Leadership:     LeadershipGroup{},
		}},
	}
	errs := ctx.Validate()
	found := false
	for _, err := range errs {
		if strings.Contains(err.Error(), "lifecycle_stage") {
			found = true
		}
	}
	if !found {
		t.Fatal("Expected lifecycle_stage validation error for 'invalid' but got none")
	}
}

func TestValidateReportsTo(t *testing.T) {
	// Valid: project reports to existing WG
	ctx := Context{
		WorkingGroups: []Group{{
			Dir:   "wg-foo",
			Name:  "Foo",
			Label: "foo",
		}},
		Projects: []Group{{
			Dir:       "project-bar",
			Name:      "Bar",
			Label:     "bar",
			ReportsTo: "wg-foo",
		}},
	}
	errs := ctx.Validate()
	for _, err := range errs {
		if strings.Contains(err.Error(), "reports_to") {
			t.Fatalf("Unexpected reports_to error: %v", err)
		}
	}

	// Valid: project reports to TAC
	ctx.Projects[0].ReportsTo = "tac"
	errs = ctx.Validate()
	for _, err := range errs {
		if strings.Contains(err.Error(), "reports_to") {
			t.Fatalf("Unexpected reports_to error for 'tac': %v", err)
		}
	}

	// Invalid: project reports to nonexistent WG
	ctx.Projects[0].ReportsTo = "wg-nonexistent"
	errs = ctx.Validate()
	found := false
	for _, err := range errs {
		if strings.Contains(err.Error(), "reports_to") {
			found = true
		}
	}
	if !found {
		t.Fatal("Expected reports_to validation error for nonexistent WG but got none")
	}

	// Invalid: committee with reports_to set
	ctx2 := Context{
		Committees: []Group{{
			Dir:       "committee-test",
			Name:      "Test",
			Label:     "test",
			ReportsTo: "wg-foo",
		}},
	}
	errs = ctx2.Validate()
	found = false
	for _, err := range errs {
		if strings.Contains(err.Error(), "reports_to") {
			found = true
		}
	}
	if !found {
		t.Fatal("Expected reports_to validation error for committee but got none")
	}
}

func TestContextComplete(t *testing.T) {
	ctx := Context{
		WorkingGroups: []Group{
			{Dir: "wg-foo", Name: "Foo", Label: "foo"},
			{Dir: "wg-bar", Name: "Bar", Label: "bar"},
		},
		Projects: []Group{
			{Dir: "project-a", Name: "A", Label: "a", ReportsTo: "wg-foo"},
			{Dir: "project-b", Name: "B", Label: "b", ReportsTo: "wg-foo"},
			{Dir: "project-c", Name: "C", Label: "c", ReportsTo: "tac"},
		},
		SIGs: []Group{
			{Dir: "sig-x", Name: "X", Label: "x", ReportsTo: "wg-foo"},
			{Dir: "sig-y", Name: "Y", Label: "y", ReportsTo: "wg-bar"},
		},
	}

	ctx.Complete()

	if len(ctx.WorkingGroups[0].ReportingProjects) != 2 {
		t.Fatalf("Expected 2 reporting projects for wg-foo, got %d", len(ctx.WorkingGroups[0].ReportingProjects))
	}
	if len(ctx.WorkingGroups[0].ReportingSIGs) != 1 {
		t.Fatalf("Expected 1 reporting SIG for wg-foo, got %d", len(ctx.WorkingGroups[0].ReportingSIGs))
	}
	if len(ctx.WorkingGroups[1].ReportingSIGs) != 1 {
		t.Fatalf("Expected 1 reporting SIG for wg-bar, got %d", len(ctx.WorkingGroups[1].ReportingSIGs))
	}
	if len(ctx.WorkingGroups[1].ReportingProjects) != 0 {
		t.Fatalf("Expected 0 reporting projects for wg-bar, got %d", len(ctx.WorkingGroups[1].ReportingProjects))
	}
}

func TestValidateDuplicateDirs(t *testing.T) {
	ctx := Context{
		WorkingGroups: []Group{{
			Dir:   "wg-foo",
			Name:  "Foo",
			Label: "foo",
		}},
		Projects: []Group{{
			Dir:   "wg-foo", // duplicate!
			Name:  "Foo",
			Label: "foo",
		}},
	}
	errs := ctx.Validate()
	found := false
	for _, err := range errs {
		if strings.Contains(err.Error(), "duplicate dir") {
			found = true
		}
	}
	if !found {
		t.Fatal("Expected duplicate dir validation error but got none")
	}
}

func TestGitHubURL(t *testing.T) {
	cases := []struct {
		name     string
		url      string
		expected string
	}{
		{
			name:     "raw github url",
			url:      "https://raw.githubusercontent.com/ossf/scorecard/main/OWNERS",
			expected: "https://github.com/ossf/scorecard/blob/main/OWNERS",
		},
		{
			name:     "non-root raw github url",
			url:      "https://raw.githubusercontent.com/ossf/scorecard/main/test/OWNERS",
			expected: "https://github.com/ossf/scorecard/blob/main/test/OWNERS",
		},
		{
			name:     "github url should be unchanged",
			url:      "https://github.com/ossf/scorecard/blob/main/test/OWNERS",
			expected: "https://github.com/ossf/scorecard/blob/main/test/OWNERS",
		},
		{
			name:     "non-github url should be unchanged",
			url:      "https://viewsource.com/github/ossf/community/generator/app.go",
			expected: "https://viewsource.com/github/ossf/community/generator/app.go",
		},
	}
	for _, c := range cases {
		actual := githubURL(c.url)
		if actual != c.expected {
			t.Errorf("FAIL %s: got: '%s' but expected: '%s'", c.name, actual, c.expected)
		}
	}
}

func TestOrgRepoPath(t *testing.T) {
	cases := []struct {
		name     string
		url      string
		expected string
	}{
		{
			name:     "raw github url",
			url:      "https://raw.githubusercontent.com/ossf/scorecard/main/OWNERS",
			expected: "ossf/scorecard/OWNERS",
		},
		{
			name:     "non-root raw github url",
			url:      "https://raw.githubusercontent.com/ossf/scorecard/main/test/OWNERS",
			expected: "ossf/scorecard/test/OWNERS",
		},
		{
			name:     "github url",
			url:      "https://github.com/ossf/scorecard/blob/main/test/OWNERS",
			expected: "ossf/scorecard/test/OWNERS",
		},
		{
			name:     "non-github url should be unchanged",
			url:      "https://viewsource.com/github/ossf/community/generator/app.go",
			expected: "https://viewsource.com/github/ossf/community/generator/app.go",
		},
	}
	for _, c := range cases {
		actual := orgRepoPath(c.url)
		if actual != c.expected {
			t.Errorf("FAIL %s: got: '%s' but expected: '%s'", c.name, actual, c.expected)
		}
	}
}
