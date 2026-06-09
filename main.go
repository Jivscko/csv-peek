package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Options struct {
	N       int
	Tail    int
	Info    bool
	Summary bool
	Filter  string
	Search  string
	Delim   rune
}

func main() {
	opts := Options{}
	flag.IntVar(&opts.N, "n", 10, "Number of rows to preview from the start")
	flag.IntVar(&opts.Tail, "tail", 0, "Number of rows to preview from the end")
	flag.BoolVar(&opts.Info, "info", false, "Show column info and statistics")
	flag.BoolVar(&opts.Summary, "summary", false, "Show full file summary")
	flag.StringVar(&opts.Filter, "filter", "", "Filter rows by column=value")
	flag.StringVar(&opts.Search, "search", "", "Search for a pattern across all columns")
	delim := flag.String("d", ",", "Field delimiter")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: csv-peek [OPTIONS] <file.csv>\n\nOptions:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	if len(*delim) > 0 {
		opts.Delim = rune((*delim)[0])
	}

	filename := flag.Arg(0)
	if err := run(filename, opts); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(filename string, opts Options) error {
	f, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("cannot open file: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(bufio.NewReader(f))
	reader.Comma = opts.Delim
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	var allRecords [][]string
	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("csv parse error: %w", err)
		}
		allRecords = append(allRecords, rec)
	}

	if len(allRecords) == 0 {
		fmt.Println("(empty file)")
		return nil
	}

	header := allRecords[0]
	data := allRecords[1:]

	switch {
	case opts.Summary:
		printSummary(filename, header, data)
	case opts.Info:
		printInfo(header, data)
	case opts.Filter != "":
		printFiltered(header, data, opts.Filter, opts.N)
	case opts.Search != "":
		printSearch(header, data, opts.Search, opts.N)
	case opts.Tail > 0:
		printTable(header, tail(data, opts.Tail))
	default:
		printTable(header, head(data, opts.N))
	}

	return nil
}

func printTable(header []string, rows [][]string) {
	widths := make([]int, len(header))
	for i, h := range header {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}
	// Cap widths
	for i := range widths {
		if widths[i] > 40 {
			widths[i] = 40
		}
	}

	sep := "+"
	for _, w := range widths {
		sep += strings.Repeat("-", w+2) + "+"
	}

	fmt.Println(sep)
	printRow(header, widths)
	fmt.Println(sep)
	for _, row := range rows {
		printRow(row, widths)
	}
	fmt.Println(sep)
	fmt.Printf("(%d rows)\n", len(rows))
}

func printRow(row []string, widths []int) {
	line := "|"
	for i, cell := range row {
		if i >= len(widths) {
			break
		}
		if len(cell) > 40 {
			cell = cell[:37] + "..."
		}
		line += fmt.Sprintf(" %-*s |", widths[i], cell)
	}
	fmt.Println(line)
}

func printSummary(filename string, header []string, data [][]string) {
	info, _ := os.Stat(filename)
	size := "unknown"
	if info != nil {
		size = humanSize(info.Size())
	}

	// Detect types
	types := make([]string, len(header))
	for i := range header {
		types[i] = detectType(data, i)
	}

	width := 36
	fmt.Println("+" + strings.Repeat("-", width) + "+")
	centerPrint("csv-peek summary", width)
	fmt.Println("+" + strings.Repeat("-", width-1) + "+")
	fmtPrintf("File:      %s\n", filepath.Base(filename))
	fmtPrintf("Rows:      %d\n", len(data))
	fmtPrintf("Columns:   %d\n", len(header))
	fmtPrintf("Size:      %s\n", size)
	fmt.Println("+" + strings.Repeat("-", width-1) + "+")
	fmt.Println("  Columns:")
	for i, h := range header {
		fmt.Printf("   [%d] %-8s (%s)\n", i, h, types[i])
	}
	fmt.Println("+" + strings.Repeat("-", width) + "+")
}

func printInfo(header []string, data [][]string) {
	for i, h := range header {
		col := extractColumn(data, i)
		colType := detectType(data, i)
		fmt.Printf("--- [%d] %s (%s) ---\n", i, h, colType)
		unique := uniqueCount(col)
		empty := emptyCount(col)
		fmt.Printf("  Values: %d | Unique: %d | Empty: %d\n", len(col), unique, empty)
		if colType == "int" || colType == "float" {
			nums := numericValues(col)
			if len(nums) > 0 {
				sort.Float64s(nums)
				fmt.Printf("  Min: %.2f | Max: %.2f | Avg: %.2f\n", nums[0], nums[len(nums)-1], avg(nums))
			}
		}
		fmt.Println()
	}
}

func printFiltered(header []string, data [][]string, filter string, n int) {
	parts := strings.SplitN(filter, "=", 2)
	if len(parts) != 2 {
		fmt.Fprintf(os.Stderr, "Invalid filter format. Use column=value\n")
		return
	}
	colName, val := parts[0], parts[1]
	colIdx := -1
	for i, h := range header {
		if strings.EqualFold(h, colName) {
			colIdx = i
			break
		}
	}
	if colIdx < 0 {
		fmt.Fprintf(os.Stderr, "Column '%s' not found\n", colName)
		return
	}
	var filtered [][]string
	for _, row := range data {
		if colIdx < len(row) && strings.EqualFold(row[colIdx], val) {
			filtered = append(filtered, row)
		}
	}
	if n > 0 && len(filtered) > n {
		filtered = filtered[:n]
	}
	printTable(header, filtered)
}

func printSearch(header []string, data [][]string, pattern string, n int) {
	re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(pattern))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid search pattern: %v\n", err)
		return
	}
	var matched [][]string
	for _, row := range data {
		for _, cell := range row {
			if re.MatchString(cell) {
				matched = append(matched, row)
				break
			}
		}
	}
	if n > 0 && len(matched) > n {
		matched = matched[:n]
	}
	printTable(header, matched)
}

// Helpers

func head(data [][]string, n int) [][]string {
	if n >= len(data) {
		return data
	}
	return data[:n]
}

func tail(data [][]string, n int) [][]string {
	if n >= len(data) {
		return data
	}
	return data[len(data)-n:]
}

func extractColumn(data [][]string, idx int) []string {
	col := make([]string, 0, len(data))
	for _, row := range data {
		if idx < len(row) {
			col = append(col, row[idx])
		} else {
			col = append(col, "")
		}
	}
	return col
}

func detectType(data [][]string, idx int) string {
	intRe := regexp.MustCompile(`^-?\d+$`)
	floatRe := regexp.MustCompile(`^-?\d+\.\d+$`)
	intCount, floatCount, total := 0, 0, 0
	for _, row := range data {
		if idx >= len(row) || row[idx] == "" {
			continue
		}
		total++
		v := strings.TrimSpace(row[idx])
		if intRe.MatchString(v) {
			intCount++
		} else if floatRe.MatchString(v) {
			floatCount++
		}
	}
	if total == 0 {
		return "string"
	}
	if intCount > total*8/10 {
		return "int"
	}
	if intCount+floatCount > total*8/10 {
		return "float"
	}
	return "string"
}

func uniqueCount(col []string) int {
	m := make(map[string]struct{})
	for _, v := range col {
		m[v] = struct{}{}
	}
	return len(m)
}

func emptyCount(col []string) int {
	c := 0
	for _, v := range col {
		if strings.TrimSpace(v) == "" {
			c++
		}
	}
	return c
}

func numericValues(col []string) []float64 {
	var nums []float64
	for _, v := range col {
		var f float64
		_, err := fmt.Sscanf(strings.TrimSpace(v), "%f", &f)
		if err == nil {
			nums = append(nums, f)
		}
	}
	return nums
}

func avg(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	return sum / float64(len(nums))
}

func humanSize(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func fmtPrintf(format string, a ...interface{}) {
	fmt.Printf("  "+format, a...)
}

func centerPrint(s string, width int) {
	pad := (width - len(s)) / 2
	if pad < 0 {
		pad = 0
	}
	fmt.Printf("|%s%s%s|\n", strings.Repeat(" ", pad), s, strings.Repeat(" ", width-pad-len(s)))
}
