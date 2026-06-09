# csv-peek

A fast CLI tool for previewing, summarizing, and filtering CSV files directly from your terminal. No need to open a spreadsheet — get the insights you need in seconds.

## Features

- Preview first/last N rows of any CSV file
- Display column names, types, and basic statistics
- Filter rows by column value
- Search for patterns across all columns
- Show row and column counts at a glance
- Handles quoted fields and custom delimiters

## Installation

```bash
# Build from source
git clone https://github.com/Jivscko/csv-peek.git
cd csv-peek
go build -o csv-peek .
sudo mv csv-peek /usr/local/bin/
```

## Usage

```bash
# Preview first 10 rows (default)
csv-peek data.csv

# Preview first 20 rows
csv-peek -n 20 data.csv

# Show last 5 rows
csv-peek -tail 5 data.csv

# Show column info and stats
csv-peek -info data.csv

# Filter rows where "status" column equals "active"
csv-peek -filter "status=active" data.csv

# Search for a pattern across all columns
csv-peek -search "error" data.csv

# Use a custom delimiter (e.g., semicolon)
csv-peek -d ";" data.csv

# Show full file summary
csv-peek -summary data.csv
```

## Example Output

```
$ csv-peek -summary users.csv
┌─────────────────────────────────┐
│         csv-peek summary        │
├─────────────────────────────────┤
│  File:      users.csv           │
│  Rows:      1,247               │
│  Columns:   6                   │
│  Size:      48.2 KB             │
├─────────────────────────────────┤
│  Columns:                       │
│   [0] id        (int)           │
│   [1] name      (string)        │
│   [2] email     (string)        │
│   [3] age       (int)           │
│   [4] status    (string)        │
│   [5] joined    (string)        │
└─────────────────────────────────┘
```

## License

MIT
