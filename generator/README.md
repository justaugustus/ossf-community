# OpenSSF Community Generator

This directory contains the Go-based documentation generator for the
OpenSSF Community repository.

## How It Works

The generator reads `groups.yaml` from the project root and produces:

1. A `README.md` for each governance group directory
2. A `group-list.md` master listing at the project root

### Pipeline

```
groups.yaml → Validate → Sort → Generate READMEs → Generate group-list.md
```

1. **Read**: Parse `groups.yaml` into typed Go structs
2. **Complete**: Populate derived fields (e.g., which projects/SIGs report
   to each WG)
3. **Sort**: Sort all lists for deterministic output
4. **Validate**: Check schema integrity and cross-references
5. **Write YAML**: Re-serialize `groups.yaml` to enforce formatting
6. **Generate**: Apply templates to produce markdown files

### Custom Content Preservation

Generated README files include markers for custom content:

```html
<!-- BEGIN CUSTOM CONTENT -->
...
<!-- END CUSTOM CONTENT -->
```

The generator extracts content between these markers before regenerating
and re-inserts it after template execution.

## Templates

| Template | Purpose |
|----------|---------|
| `header.tmpl` | Auto-generated file warning (included in all templates) |
| `wg_readme.tmpl` | Working Group README |
| `project_readme.tmpl` | Project README |
| `sig_readme.tmpl` | Special Interest Group README |
| `committee_readme.tmpl` | Committee README |
| `list.tmpl` | Master group listing (`group-list.md`) |

## Usage

From the project root:

```bash
# Generate all documentation
make generate

# Generate a specific group
WHAT=wg-best-practices make generate

# Run tests
make test

# Verify generated docs match groups.yaml
make verify
```

## Testing

Tests use a `testdata/` directory with fixture YAML and markdown files, and
a `generated/` directory for test output (gitignored).

```bash
go test -v ./generator/...
```
