A simple and fast CLI for checking CSV files for errors.


## Usage

```text
csvcheck [ -options ] < <file.csv>
```


## Options

```text
-c             Collect all csv errors and output the list at the end
-s             Print summary info (valid/invalid, total columns, total rows)
-sj            Print summary info as a JSON string
-q             Silently terminate with exit(1) upon the first error encountered in the CSV
-d             Fields separator (default: comma)
-h, --help     Help
-v, --version  Version
```


## Examples
```shell
# List all errors
csvcheck -c < file.csv

# Get check summary as a JSON
csvcheck -sj < file.csv

# Check gzipped csv file
zcat "file.csv.gz" | csvcheck && echo "ok" || echo "(!) error"
```




