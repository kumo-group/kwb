
#!/usr/bin/env python3

from pathlib import Path
import re
import subprocess
import sys


TABLES = {
    "host.go": ("TableHost", "TypeInt64"),
    "url.go": ("TableURL", "TypeString"),
    "seed.go": ("TableSeed", "TypeString"),
    "seed_config.go": ("TableSeedConfig", "TypeInt64"),
    "seed_source.go": ("TableSeedSource", "TypeString"),
    "discovery.go": ("TableDiscovery", "TypeString"),
    "link.go": ("TableLink", "TypeString"),
    "crawl_run.go": ("TableCrawlRun", "TypeString"),
    "fetch.go": ("TableFetch", "TypeString"),
    "seed_import.go": ("TableSeedImport", "TypeString"),
    "seed_import_items.go": ("TableSeedImportItem", "TypeString"),
}

MODELS = [
    "Host",
    "URL",
    "Seed",
    "SeedConfig",
    "SeedSource",
    "Discovery",
    "Link",
    "CrawlRun",
    "Fetch",
    "SeedImport",
    "SeedImportItem",
]


def fail(message):
    raise RuntimeError(message)


def find_root():
    for path in (Path.cwd(), Path(__file__).resolve().parent):
        if (path / "server/kwd/kdb/initialize_mysql.go").is_file():
            return path.resolve()
    fail("cannot find repository root")


ROOT = find_root()
KDB = "server/kwd/kdb"
SCHEMA = f"{KDB}/schema"


def load(rel):
    path = ROOT / rel
    if not path.is_file():
        fail(f"file not found: {rel}")
    return path.read_text(encoding="utf-8")


def replace_exact(content, old, new, expected, label):
    count = content.count(old)
    if count != expected:
        fail(f"{label}: expected {expected} occurrence(s), found {count}")
    return content.replace(old, new)


def patch_types(content):
    content = replace_exact(
        content,
        '''type Column struct {
	Name     string   `json:"name"`
	Type     DataType `json:"type"`
	Nullable bool     `json:"nullable"`
}''',
        '''type Column struct {
	Name     string   `json:"name"`
	Type     DataType `json:"type"`
	Length   int      `json:"length,omitempty"`
	Nullable bool     `json:"nullable"`
}''',
        1,
        "schema/types.go Column",
    )

    content = replace_exact(
        content,
        '''type Table struct {
	Name    string   `json:"name"`
	Columns []Column `json:"columns"`
}''',
        '''type Table struct {
	Name       string   `json:"name"`
	PrimaryKey string   `json:"primary_key,omitempty"`
	Columns    []Column `json:"columns"`
}''',
        1,
        "schema/types.go Table",
    )
    return content


def patch_table_file(content, rel, table_name, id_type):
    content = replace_exact(
        content,
        f"\t\tName: {table_name},\n\t\tColumns:",
        f'\t\tName: {table_name},\n\t\tPrimaryKey: "id",\n\t\tColumns:',
        1,
        f"{rel} primary key",
    )

    old_id = f'{{Name: "id", Type: {id_type}}}'
    if id_type == "TypeString":
        new_id = '{Name: "id", Type: TypeString, Length: 191}'
    else:
        new_id = old_id

    return replace_exact(
        content,
        old_id,
        new_id,
        1,
        f"{rel} id column",
    )


def patch_models(content):
    for model in MODELS:
        pattern = re.compile(
            rf"^type {re.escape(model)} struct \{{.*?^\}}",
            re.MULTILINE | re.DOTALL,
        )
        match = pattern.search(content)
        if not match:
            fail(f"model.go: {model} struct not found")

        block = match.group(0)

        id_pattern = re.compile(
            r'^(\s*ID\s+(?:int64|string)\s+`json:"id")'
            r'(?:\s+gorm:"[^"]*")?'
            r'(`)$',
            re.MULTILINE,
        )

        updated, count = id_pattern.subn(
            lambda m: (
                m.group(1)
                + ' gorm:"primaryKey;autoIncrement:false"'
                + m.group(2)
            ),
            block,
        )

        if count != 1:
            fail(
                f"model.go: {model}.ID expected exactly 1 match, found {count}"
            )

        content = content[:match.start()] + updated + content[match.end():]

    return content


def patch_initializer(content):
    old_mapping = "initializeMySQLDataType(column.Type)"

    # There are exactly two call sites:
    # CREATE TABLE and existing-column validation.
    content = replace_exact(
        content,
        old_mapping,
        "initializeMySQLColumnType(column)",
        2,
        "initialize_mysql.go type mapping",
    )

    content = replace_exact(
        content,
        '''	statement := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (%s)",''',
        '''	if table.PrimaryKey != "" {
		columns = append(columns,
			"PRIMARY KEY ("+initializeMySQLQuoteIdentifier(table.PrimaryKey)+")",
		)
	}

	statement := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (%s)",''',
        1,
        "initialize_mysql.go CREATE TABLE",
    )

    content = replace_exact(
        content,
        '''		actualType := strings.ToUpper(actual.DatabaseTypeName())
		if actualType != expectedType {''',
        '''		actualType := strings.ToUpper(actual.DatabaseTypeName())
		expectedBaseType := expectedType
		if index := strings.IndexByte(expectedBaseType, '('); index >= 0 {
			expectedBaseType = expectedBaseType[:index]
		}
		if actualType != expectedBaseType {''',
        1,
        "initialize_mysql.go type comparison",
    )

    content = replace_exact(
        content,
        '''func initializeMySQLDataType(dataType schema.DataType) (string, error) {
	switch dataType {''',
        '''func initializeMySQLColumnType(column schema.Column) (string, error) {
	if column.Type == schema.TypeString && column.Length > 0 {
		return fmt.Sprintf("VARCHAR(%d)", column.Length), nil
	}
	return initializeMySQLDataType(column.Type)
}

func initializeMySQLDataType(dataType schema.DataType) (string, error) {
	switch dataType {''',
        1,
        "initialize_mysql.go column type helper",
    )

    return content


def patch_readme(content):
    old = (
        "This package describes table and column names, logical data types, "
        "and nullability. It does not currently describe primary keys, "
        "unique constraints, indexes, foreign keys, defaults, or migration "
        "steps. Do not infer that a relationship is enforced by the database "
        "merely because columns use corresponding `*_id` names."
    )
    new = (
        "This package describes table and column names, logical data types, "
        "column lengths, nullability, and each table's primary key. Every "
        "table declares `id` as its primary key. It does not describe unique "
        "constraints, indexes, foreign keys, defaults, or migration steps. "
        "Do not infer that a relationship is enforced by the database merely "
        "because columns use corresponding `*_id` names."
    )
    return replace_exact(content, old, new, 1, "schema/README.md scope")


def build_changes():
    changes = {}

    # Schema types.
    rel = f"{SCHEMA}/types.go"
    changes[rel] = patch_types(load(rel))

    # Each table definition.
    for filename, (table_name, id_type) in TABLES.items():
        rel = f"{SCHEMA}/{filename}"
        changes[rel] = patch_table_file(
            load(rel), rel, table_name, id_type
        )

    # GORM models.
    rel = f"{KDB}/model.go"
    changes[rel] = patch_models(load(rel))

    # MySQL initialization.
    rel = f"{KDB}/initialize_mysql.go"
    changes[rel] = patch_initializer(load(rel))

    # Schema documentation.
    rel = f"{SCHEMA}/README.md"
    changes[rel] = patch_readme(load(rel))

    return changes


def run(command):
    print("+", " ".join(command))
    subprocess.run(command, cwd=ROOT, check=True)

def main():
    print("Checking source files and patch locations...")
    changes = build_changes()

    # No files are written before every patch location has passed validation.
    originals = {
        rel: load(rel)
        for rel in changes
    }

    print(f"Preflight passed: {len(changes)} files.")
    print("Applying changes...")

    for rel, content in changes.items():
        (ROOT / rel).write_text(content, encoding="utf-8")

    go_files = [
        rel for rel in changes
        if rel.endswith(".go")
    ]

    if go_files:
        run(["gofmt", "-w", *[str(ROOT / rel) for rel in go_files]])

    print("Patch applied successfully.")
    print("Modified files:")
    for rel in changes:
        print(f"  {rel}")

if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        sys.exit(1)
