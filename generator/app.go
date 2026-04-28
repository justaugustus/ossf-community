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
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/template"

	yaml "gopkg.in/yaml.v3"
)

const (
	readmeTemplate = "readme.tmpl"
	listTemplate   = "list.tmpl"
	headerTemplate = "header.tmpl"

	groupsYamlFile = "groups.yaml"
	groupListOutput = "group-list.md"
	indexFilename  = "README.md"

	beginCustomMarkdown = "<!-- BEGIN CUSTOM CONTENT -->"
	endCustomMarkdown   = "<!-- END CUSTOM CONTENT -->"

	regexRawGitHubURL = "https://raw.githubusercontent.com/(?P<org>[^/]+)/(?P<repo>[^/]+)/(?P<branch>[^/]+)/(?P<path>.*)"
	regexGitHubURL    = "https://github.com/(?P<org>[^/]+)/(?P<repo>[^/]+)/(blob|tree)/(?P<branch>[^/]+)/(?P<path>.*)"
)

var (
	baseGeneratorDir = ""
	templateDir      = "generator"
)

// FoldedString is a string that will be serialized in FoldedStyle by go-yaml
type FoldedString string

// MarshalYAML customizes how FoldedStrings will be serialized by go-yaml
func (x FoldedString) MarshalYAML() (interface{}, error) {
	return &yaml.Node{
		Kind:  yaml.ScalarNode,
		Style: yaml.FoldedStyle,
		Value: string(x),
	}, nil
}

// Person represents an individual person holding a role in a group.
type Person struct {
	GitHub  string
	Name    string
	Company string `yaml:"company,omitempty"`
	Email   string `yaml:"email,omitempty"`
}

// Meeting represents a regular meeting for a group.
type Meeting struct {
	Description   string
	Day           string
	Time          string
	TZ            string
	Frequency     string
	URL           string `yaml:",omitempty"`
	ArchiveURL    string `yaml:"archive_url,omitempty"`
	RecordingsURL string `yaml:"recordings_url,omitempty"`
	CalendarURL   string `yaml:"calendar_url,omitempty"`
}

// Contact represents the various contact points for a group.
type Contact struct {
	Slack              string       `yaml:",omitempty"`
	MailingList        string       `yaml:"mailing_list,omitempty"`
	PrivateMailingList string       `yaml:"private_mailing_list,omitempty"`
	GithubTeams        []GithubTeam `yaml:"teams,omitempty"`
}

// GithubTeam represents a specific GitHub Team.
type GithubTeam struct {
	Name        string
	Description string `yaml:",omitempty"`
}

// LeadershipGroup represents the different groups of leaders within a group
type LeadershipGroup struct {
	Chairs         []Person
	TechnicalLeads []Person `yaml:"tech_leads,omitempty"`
	EmeritusLeads  []Person `yaml:"emeritus_leads,omitempty"`
}

// PrefixToPersonMap returns a map of prefix to persons, useful for iteration over all persons
func (g *LeadershipGroup) PrefixToPersonMap() map[string][]Person {
	return map[string][]Person{
		"chair":         g.Chairs,
		"tech_lead":     g.TechnicalLeads,
		"emeritus_lead": g.EmeritusLeads,
	}
}

// Owners returns a sorted and de-duped list of owners for a LeadershipGroup
func (g *LeadershipGroup) Owners() []Person {
	o := append(g.Chairs, g.TechnicalLeads...)

	sort.Slice(o, func(i, j int) bool {
		return o[i].GitHub < o[j].GitHub
	})

	seen := make(map[string]struct{}, len(o))
	i := 0
	for _, p := range o {
		if _, ok := seen[p.GitHub]; ok {
			continue
		}
		seen[p.GitHub] = struct{}{}
		o[i] = p
		i++
	}
	return o[:i]
}

// Group represents an organizational unit in the OpenSSF community.
type Group struct {
	Dir              string
	Name             string
	MissionStatement FoldedString `yaml:"mission_statement,omitempty"`
	CharterLink      string       `yaml:"charter_link,omitempty"`
	Label            string
	LifecycleStage   string   `yaml:"lifecycle_stage,omitempty"`
	ReportsTo        string   `yaml:"reports_to,omitempty"`
	Repository       string   `yaml:"repository,omitempty"`
	Website          string   `yaml:"website,omitempty"`
	StaffContact     string   `yaml:"staff_contact,omitempty"`
	Leadership       LeadershipGroup `yaml:"leadership"`
	Meetings         []Meeting       `yaml:",omitempty"`
	Contact          Contact
	TACLiaison       Person `yaml:"tac_liaison,omitempty"`

	// Computed fields, not stored in YAML
	ReportingProjects []string `yaml:"-"`
	ReportingSIGs     []string `yaml:"-"`
}

// DirName returns the expected directory name for a group given its prefix and name
func (g *Group) DirName(prefix string) string {
	return DirName(prefix, g.Name)
}

// DirName constructs a directory name from a prefix and a group name
func DirName(prefix, name string) string {
	return fmt.Sprintf("%s-%s", prefix, strings.ToLower(strings.Replace(name, " ", "-", -1)))
}

// LabelName returns the expected label for a given group
func (g *Group) LabelName(prefix string) string {
	return strings.Replace(g.DirName(prefix), fmt.Sprintf("%s-", prefix), "", 1)
}

// Context is the context for the groups.yaml file.
type Context struct {
	WorkingGroups []Group `yaml:"working_groups"`
	Projects      []Group `yaml:"projects"`
	SIGs          []Group `yaml:"sigs"`
	Committees    []Group `yaml:"committees"`
}

func index(groups []Group, predicate func(Group) bool) int {
	for i, group := range groups {
		if predicate(group) {
			return i
		}
	}
	return -1
}

// PrefixToGroupMap returns a map of prefix to groups, useful for iteration over all groups
func (c *Context) PrefixToGroupMap() map[string][]Group {
	return map[string][]Group{
		"wg":        c.WorkingGroups,
		"project":   c.Projects,
		"sig":       c.SIGs,
		"committee": c.Committees,
	}
}

// Complete populates derived portions of the Context struct
func (c *Context) Complete() {
	// Build reverse maps: populate ReportingProjects and ReportingSIGs on WGs
	for _, project := range c.Projects {
		if project.ReportsTo == "" || project.ReportsTo == "tac" {
			continue
		}
		for i, wg := range c.WorkingGroups {
			if wg.Dir == project.ReportsTo {
				c.WorkingGroups[i].ReportingProjects = append(c.WorkingGroups[i].ReportingProjects, project.Name)
			}
		}
	}
	for _, sig := range c.SIGs {
		if sig.ReportsTo == "" {
			continue
		}
		for i, wg := range c.WorkingGroups {
			if wg.Dir == sig.ReportsTo {
				c.WorkingGroups[i].ReportingSIGs = append(c.WorkingGroups[i].ReportingSIGs, sig.Name)
			}
		}
	}
}

// Sort sorts all lists within the Context struct
func (c *Context) Sort() {
	for _, groups := range c.PrefixToGroupMap() {
		sort.Slice(groups, func(i, j int) bool {
			return groups[i].Dir < groups[j].Dir
		})
		for _, group := range groups {
			sort.Strings(group.ReportingProjects)
			sort.Strings(group.ReportingSIGs)
			for _, people := range [][]Person{
				group.Leadership.Chairs,
				group.Leadership.TechnicalLeads,
				group.Leadership.EmeritusLeads} {
				sort.Slice(people, func(i, j int) bool {
					return people[i].GitHub < people[j].GitHub
				})
			}
			sort.Slice(group.Meetings, func(i, j int) bool {
				return group.Meetings[i].Description < group.Meetings[j].Description
			})
			sort.Slice(group.Contact.GithubTeams, func(i, j int) bool {
				return group.Contact.GithubTeams[i].Name < group.Contact.GithubTeams[j].Name
			})
		}
	}
}

// validLifecycleStages are the allowed values for LifecycleStage
var validLifecycleStages = map[string]bool{
	"":           true,
	"sandbox":    true,
	"incubating": true,
	"graduated":  true,
	"archived":   true,
}

// Validate returns a list of errors encountered while validating a Context
func (c *Context) Validate() []error {
	errors := []error{}
	people := map[string]Person{}

	// Collect all dirs to check for duplicates
	allDirs := map[string]string{} // dir -> prefix

	for prefix, groups := range c.PrefixToGroupMap() {
		for _, group := range groups {
			// Check for duplicate dirs across all group types
			if existingPrefix, ok := allDirs[group.Dir]; ok {
				errors = append(errors, fmt.Errorf("duplicate dir %q: found in both %s and %s", group.Dir, existingPrefix, prefix))
			}
			allDirs[group.Dir] = prefix

			expectedDir := group.DirName(prefix)
			if expectedDir != group.Dir {
				errors = append(errors, fmt.Errorf("expected dir: %s, got: %s", expectedDir, group.Dir))
			}
			expectedLabel := group.LabelName(prefix)
			if expectedLabel != group.Label {
				errors = append(errors, fmt.Errorf("%s: expected label: %s, got: %s", group.Dir, expectedLabel, group.Label))
			}

			// Validate lifecycle stage
			if !validLifecycleStages[group.LifecycleStage] {
				errors = append(errors, fmt.Errorf("%s: invalid lifecycle_stage: %q (must be one of: sandbox, incubating, graduated, archived, or empty)", group.Dir, group.LifecycleStage))
			}

			// Validate ReportsTo
			switch prefix {
			case "project":
				if group.ReportsTo != "" && group.ReportsTo != "tac" {
					if index(c.WorkingGroups, func(g Group) bool { return g.Dir == group.ReportsTo }) == -1 {
						errors = append(errors, fmt.Errorf("%s: reports_to references unknown working group: %s", group.Dir, group.ReportsTo))
					}
				}
			case "sig":
				if group.ReportsTo != "" {
					if index(c.WorkingGroups, func(g Group) bool { return g.Dir == group.ReportsTo }) == -1 {
						errors = append(errors, fmt.Errorf("%s: reports_to references unknown working group: %s", group.Dir, group.ReportsTo))
					}
				}
			case "committee":
				if group.ReportsTo != "" {
					errors = append(errors, fmt.Errorf("%s: committees should not have reports_to (they report to the Governing Board)", group.Dir))
				}
			}

			// Validate leadership
			for rolePrefix, persons := range group.Leadership.PrefixToPersonMap() {
				for _, person := range persons {
					if person.GitHub == "" {
						errors = append(errors, fmt.Errorf("%s: %s: github is empty but should be set", group.Dir, rolePrefix))
						continue
					}
					if val, ok := people[person.GitHub]; ok {
						if rolePrefix != "emeritus_lead" {
							if val.Email != person.Email {
								errors = append(errors, fmt.Errorf("%s: %s email: %q does not match other entries %q", group.Dir, val.GitHub, val.Email, person.Email))
							}
							if val.Company != person.Company {
								errors = append(errors, fmt.Errorf("%s: %s company: %q does not match other entries %q", group.Dir, val.GitHub, val.Company, person.Company))
							}
						}
						if val.Name != person.Name {
							errors = append(errors, fmt.Errorf("%s: %s: expected person: %v, got: %v", group.Dir, rolePrefix, val, person))
						}
					} else if rolePrefix != "emeritus_lead" {
						people[person.GitHub] = person
					}
					if person.Name == "" {
						errors = append(errors, fmt.Errorf("%s: %s: name is empty but should be set", group.Dir, person.GitHub))
					}
					if rolePrefix == "emeritus_lead" && person.Company != "" {
						errors = append(errors, fmt.Errorf("%s: emeritus leads should not have company specified; company specified for: %s", group.Dir, person.Name))
					}
				}
			}
		}
	}
	return errors
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func createDirIfNotExists(path string) error {
	if !pathExists(path) {
		return os.MkdirAll(path, 0755)
	}
	return nil
}

func getExistingContent(path string, fileFormat string) (string, error) {
	capture := false
	var captured []string

	beginMarker := ""
	endMarker := ""
	switch fileFormat {
	case "markdown":
		beginMarker = beginCustomMarkdown
		endMarker = endCustomMarkdown
	case "":
		return "", nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	for _, line := range strings.Split(string(content), "\n") {
		if strings.Contains(line, endMarker) {
			capture = false
		}
		if capture {
			captured = append(captured, line)
		}
		if strings.Contains(line, beginMarker) {
			capture = true
		}
	}

	return strings.Join(captured, "\n"), nil
}

var funcMap = template.FuncMap{
	"tzUrlEncode":    tzURLEncode,
	"trimSpace":      strings.TrimSpace,
	"trimSuffix":     strings.TrimSuffix,
	"githubURL":      githubURL,
	"orgRepoPath":    orgRepoPath,
	"toUpper":        strings.ToUpper,
	"lifecycleEmoji": lifecycleEmoji,
}

// lifecycleEmoji returns an emoji indicator for a lifecycle stage
func lifecycleEmoji(stage string) string {
	switch stage {
	case "sandbox":
		return "Sandbox"
	case "incubating":
		return "Incubating"
	case "graduated":
		return "Graduated"
	case "archived":
		return "Archived"
	default:
		return ""
	}
}

// githubURL converts a raw GitHub url into a regular GitHub url
func githubURL(url string) string {
	re := regexp.MustCompile(regexRawGitHubURL)
	mat := re.FindStringSubmatchIndex(url)
	if mat == nil {
		return url
	}
	result := re.ExpandString([]byte{}, "https://github.com/${org}/${repo}/blob/${branch}/${path}", url, mat)
	return string(result)
}

// orgRepoPath converts a GitHub url to a string of form 'org/repo/path/to/file'
func orgRepoPath(url string) string {
	for _, regex := range []string{regexRawGitHubURL, regexGitHubURL} {
		re := regexp.MustCompile(regex)
		mat := re.FindStringSubmatchIndex(url)
		if mat == nil {
			continue
		}
		result := re.ExpandString([]byte{}, "${org}/${repo}/${path}", url, mat)
		return string(result)
	}
	return url
}

// tzURLEncode returns a url encoded string without the + shortcut
func tzURLEncode(tz string) string {
	return strings.Replace(url.QueryEscape(tz), "+", "%20", -1)
}

func writeTemplate(templatePath, outputPath string, fileFormat string, data interface{}) error {
	t, err := template.New(filepath.Base(templatePath)).
		Funcs(funcMap).
		ParseFiles(templatePath, filepath.Join(baseGeneratorDir, templateDir, headerTemplate))
	if err != nil {
		return err
	}

	if !pathExists(outputPath) {
		_, err = os.Create(outputPath)
		if err != nil {
			return err
		}
	}

	f, err := os.OpenFile(outputPath, os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	content, err := getExistingContent(outputPath, fileFormat)
	if err != nil {
		return err
	}

	f.Truncate(0)

	err = t.Execute(f, data)
	if err != nil {
		return err
	}

	writeCustomContentBlock(f, content, fileFormat)

	return nil
}

func writeCustomContentBlock(f *os.File, content string, fileFormat string) {
	beginMarker := ""
	endMarker := ""
	switch fileFormat {
	case "markdown":
		beginMarker = beginCustomMarkdown
		endMarker = endCustomMarkdown
	case "":
		return
	}

	lines := []string{beginMarker, "\n", content, "\n", endMarker, "\n"}
	for _, line := range lines {
		f.Write([]byte(line))
	}
}

func createGroupReadme(groups []Group, prefix string) error {
	var selectedGroupName *string
	if envVal, ok := os.LookupEnv("WHAT"); ok {
		selectedGroupName = &envVal
	}

	for _, group := range groups {
		if selectedGroupName != nil && !strings.HasSuffix(group.Dir, *selectedGroupName) {
			fmt.Printf("Skipping %s/README.md\n", group.Dir)
			continue
		}

		fmt.Printf("Generating %s/README.md\n", group.Dir)

		outputDir := filepath.Join(baseGeneratorDir, group.Dir)
		if err := createDirIfNotExists(outputDir); err != nil {
			return err
		}

		outputPath := filepath.Join(outputDir, indexFilename)
		readmePath := filepath.Join(baseGeneratorDir, templateDir, fmt.Sprintf("%s_%s", prefix, readmeTemplate))
		if err := writeTemplate(readmePath, outputPath, "markdown", group); err != nil {
			return err
		}
	}

	return nil
}

func readYaml(path string, data interface{}) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	return decoder.Decode(data)
}

func writeYaml(data interface{}, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	enc := yaml.NewEncoder(file)
	enc.SetIndent(2)
	return enc.Encode(data)
}

func main() {
	yamlPath := filepath.Join(baseGeneratorDir, groupsYamlFile)
	var ctx Context

	err := readYaml(yamlPath, &ctx)
	if err != nil {
		log.Fatal(err)
	}

	ctx.Complete()

	ctx.Sort()

	fmt.Printf("Validating %s\n", yamlPath)
	errs := ctx.Validate()
	if len(errs) != 0 {
		for _, err := range errs {
			fmt.Fprintf(os.Stderr, "ERROR: %s\n", err.Error())
		}
		os.Exit(1)
	}

	// Write the Context struct back to yaml to enforce formatting
	err = writeYaml(&ctx, yamlPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Generating group READMEs")
	for prefix, groups := range ctx.PrefixToGroupMap() {
		err = createGroupReadme(groups, prefix)
		if err != nil {
			log.Fatal(err)
		}
	}

	fmt.Println("Generating group-list.md")
	outputPath := filepath.Join(baseGeneratorDir, groupListOutput)
	err = writeTemplate(filepath.Join(baseGeneratorDir, templateDir, listTemplate), outputPath, "markdown", ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Finished generation!")
}
