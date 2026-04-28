# Contributing to OpenSSF Community

Thank you for your interest in contributing to the OpenSSF Community
repository!

## How to Update Group Information

All governance group information is maintained in a single file:
[`groups.yaml`](groups.yaml).

### Steps

1. Fork and clone this repository.
2. Edit `groups.yaml` with your changes (e.g., adding leadership info,
   updating meeting details, changing lifecycle stage).
3. Run the generator to update all documentation:
   ```bash
   make generate
   ```
4. Run tests and verification to ensure everything is valid:
   ```bash
   make test
   make verify
   ```
5. Commit your changes and open a pull request.

### What Can Be Updated

- **Leadership**: Add or update chairs, technical leads, and emeritus leads
  for any group.
- **Meetings**: Add meeting schedules with day, time, timezone, frequency,
  and links to meeting notes, recordings, and calendars.
- **Contact**: Add Slack channels, mailing lists, and GitHub team
  references.
- **Mission Statements**: Update the description of a group's purpose.
- **Lifecycle Stage**: Propose changes to a group's lifecycle stage
  (requires TAC approval).

### Adding Custom Content to a Group README

Each generated README has a section for custom content between markers:

```html
<!-- BEGIN CUSTOM CONTENT -->
Your content here (will be preserved across regenerations)
<!-- END CUSTOM CONTENT -->
```

You can add group-specific documentation, links, or resources in this
section. It will be preserved when `make generate` is run.

### groups.yaml Schema

```yaml
working_groups:  # or: projects, sigs, committees
  - dir: wg-example           # Directory name (must match prefix-name pattern)
    name: Example              # Display name
    label: example             # GitHub label (auto-derived from name)
    mission_statement: >       # Multi-line description
      Description of the group's purpose.
    lifecycle_stage: sandbox   # sandbox, incubating, graduated, archived
    reports_to: wg-parent      # WG dir name or "tac" (projects/SIGs only)
    repository: github.com/ossf/example  # GitHub repository
    website: example.dev       # Optional website
    staff_contact: Name        # OpenSSF staff contact
    charter_link: charter.md   # Optional link to charter document
    leadership:
      chairs:
        - github: username
          name: Full Name
          company: Company
          email: user@example.com
      tech_leads: []           # Optional
      emeritus_leads: []       # Optional
    meetings:
      - description: Regular Meeting
        day: Tuesday
        time: "10:00"
        tz: PT (Pacific Time)
        frequency: biweekly
        url: https://zoom.us/...
        archive_url: https://docs.google.com/...
        recordings_url: https://youtube.com/...
    contact:
      slack: example-channel
      mailing_list: https://lists.openssf.org/...
    tac_liaison:
      github: liaison-user
      name: Liaison Name
```

## Developer Certificate of Origin

This project uses the
[Developer Certificate of Origin](https://developercertificate.org/) (DCO).
All commits must be signed off:

```bash
git commit -s -m "your message"
```

## Code of Conduct

This project follows the
[OpenSSF Code of Conduct](https://openssf.org/community/code-of-conduct/).
