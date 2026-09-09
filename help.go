package main

const Help = `                     _               _
                    | |             | |
   ___ _____   _____| |__   ___  ___| | __
  / __/ __\ \ / / __| '_ \ / _ \/ __| |/ /
 | (__\__ \\ V / (__| | | |  __/ (__|   <  v%v
  \___|___/ \_/ \___|_| |_|\___|\___|_|\_\ https://tpkn.me

A simple and fast CLI for checking CSV files for errors.

Usage:
  csvcheck [ -options ] < <file.csv>

Options:
  -c             Collect all csv errors and output the list at the end
  -s             Print summary info (valid/invalid, total columns, total rows)
  -sj            Print summary info as a JSON string
  -q             Silently terminate with exit(1) upon the first error encountered in the CSV
  -d             Fields separator (default: comma)
  -h, --help     Help
  -v, --version  Version

Examples:
  # List all errors
  csvcheck -c < file.csv

  # Get check summary as a JSON
  csvcheck -sj < file.csv

  # Check gzipped csv file
  zcat "file.csv.gz" | csvcheck && echo "ok" || echo "(!) error"
`
