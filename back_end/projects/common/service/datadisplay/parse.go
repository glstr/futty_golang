package datadisplay

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

const (
	maxFileBytes = 8 << 20
	maxRows      = 20000
	maxCols      = 100
)

type Column struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"` // string | number | bool
}

type ParsedTable struct {
	Format  string
	Columns []Column
	Rows    []map[string]any
}

func detectFormat(fileName string, contentType string) string {
	n := strings.ToLower(fileName)
	switch {
	case strings.HasSuffix(n, ".json"):
		return "json"
	case strings.HasSuffix(n, ".xlsx"), strings.HasSuffix(n, ".xlsm"):
		return "xlsx"
	case strings.HasSuffix(n, ".xls"):
		return "xls"
	case strings.HasSuffix(n, ".tsv"):
		return "tsv"
	case strings.HasSuffix(n, ".csv"):
		return "csv"
	case strings.HasSuffix(n, ".txt"):
		return "txt"
	}
	ct := strings.ToLower(contentType)
	if strings.Contains(ct, "json") {
		return "json"
	}
	if strings.Contains(ct, "sheet") || strings.Contains(ct, "excel") {
		return "xlsx"
	}
	return "txt"
}

func ParseBytes(fileName, contentType string, data []byte) (*ParsedTable, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("文件为空")
	}
	if len(data) > maxFileBytes {
		return nil, fmt.Errorf("文件超过 8MB 限制")
	}
	format := detectFormat(fileName, contentType)
	var t *ParsedTable
	var err error
	switch format {
	case "json":
		t, err = parseJSON(data)
	case "xlsx", "xls":
		t, err = parseExcel(data)
		format = "xlsx"
	case "csv", "tsv", "txt":
		t, err = parseDelimited(data, format)
	default:
		return nil, fmt.Errorf("不支持的格式")
	}
	if err != nil {
		return nil, err
	}
	t.Format = format
	if err := validateTable(t); err != nil {
		return nil, err
	}
	inferTypes(t)
	return t, nil
}

func validateTable(t *ParsedTable) error {
	if t == nil || len(t.Columns) == 0 {
		return fmt.Errorf("未解析到表头列")
	}
	if len(t.Columns) > maxCols {
		return fmt.Errorf("列数超过 %d", maxCols)
	}
	if len(t.Rows) > maxRows {
		return fmt.Errorf("行数超过 %d", maxRows)
	}
	return nil
}

func uniqueKeys(headers []string) []string {
	seen := map[string]int{}
	out := make([]string, len(headers))
	for i, h := range headers {
		h = strings.TrimSpace(h)
		if h == "" {
			h = fmt.Sprintf("col_%d", i+1)
		}
		base := h
		if n, ok := seen[base]; ok {
			seen[base] = n + 1
			h = fmt.Sprintf("%s_%d", base, n+1)
		} else {
			seen[base] = 1
		}
		out[i] = h
	}
	return out
}

func rowsFromMatrix(headers []string, matrix [][]string) *ParsedTable {
	keys := uniqueKeys(headers)
	cols := make([]Column, len(keys))
	for i, k := range keys {
		cols[i] = Column{Key: k, Label: k, Type: "string"}
	}
	rows := make([]map[string]any, 0, len(matrix))
	for _, line := range matrix {
		m := map[string]any{}
		for i, k := range keys {
			var v string
			if i < len(line) {
				v = line[i]
			}
			m[k] = v
		}
		rows = append(rows, m)
	}
	return &ParsedTable{Columns: cols, Rows: rows}
}

func parseJSON(data []byte) (*ParsedTable, error) {
	data = bytes.TrimSpace(data)
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	var anyVal any
	if err := json.Unmarshal(data, &anyVal); err != nil {
		return nil, fmt.Errorf("JSON 解析失败: %v", err)
	}
	switch v := anyVal.(type) {
	case []any:
		if len(v) == 0 {
			return nil, fmt.Errorf("JSON 数组为空")
		}
		// array of objects
		if _, ok := v[0].(map[string]any); ok {
			return fromObjectArray(v)
		}
		// array of arrays
		if _, ok := v[0].([]any); ok {
			return fromArrayArray(v)
		}
		return nil, fmt.Errorf("JSON 数组元素需为对象或数组")
	case map[string]any:
		if rows, ok := v["rows"].([]any); ok {
			if colsRaw, ok := v["columns"].([]any); ok {
				headers := make([]string, 0, len(colsRaw))
				for _, c := range colsRaw {
					headers = append(headers, fmt.Sprint(c))
				}
				matrix := make([][]string, 0, len(rows))
				for _, r := range rows {
					arr, ok := r.([]any)
					if !ok {
						return nil, fmt.Errorf("rows 元素需为数组")
					}
					line := make([]string, len(arr))
					for i, x := range arr {
						line[i] = fmt.Sprint(x)
					}
					matrix = append(matrix, line)
				}
				return rowsFromMatrix(headers, matrix), nil
			}
			return fromObjectArray(rows)
		}
		// single object → one row
		return fromObjectArray([]any{v})
	default:
		return nil, fmt.Errorf("JSON 根节点需为数组或对象")
	}
}

func fromObjectArray(arr []any) (*ParsedTable, error) {
	keyOrder := []string{}
	seen := map[string]bool{}
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("JSON 数组元素不是对象")
		}
		for k := range m {
			if !seen[k] {
				seen[k] = true
				keyOrder = append(keyOrder, k)
			}
		}
	}
	if len(keyOrder) == 0 {
		return nil, fmt.Errorf("对象无字段")
	}
	keys := uniqueKeys(keyOrder)
	// remap if uniqueKeys changed names - use original order with uniqueKeys on labels
	cols := make([]Column, len(keys))
	for i, k := range keys {
		cols[i] = Column{Key: k, Label: k, Type: "string"}
	}
	rows := make([]map[string]any, 0, len(arr))
	for _, item := range arr {
		m := item.(map[string]any)
		row := map[string]any{}
		for i, orig := range keyOrder {
			k := keys[i]
			if val, ok := m[orig]; ok {
				row[k] = normalizeJSONValue(val)
			} else {
				row[k] = ""
			}
		}
		rows = append(rows, row)
	}
	return &ParsedTable{Columns: cols, Rows: rows}, nil
}

func fromArrayArray(arr []any) (*ParsedTable, error) {
	if len(arr) < 2 {
		return nil, fmt.Errorf("二维数组至少需要表头与一行数据")
	}
	head, ok := arr[0].([]any)
	if !ok {
		return nil, fmt.Errorf("首行需为数组")
	}
	headers := make([]string, len(head))
	for i, x := range head {
		headers[i] = fmt.Sprint(x)
	}
	matrix := make([][]string, 0, len(arr)-1)
	for _, r := range arr[1:] {
		lineAny, ok := r.([]any)
		if !ok {
			return nil, fmt.Errorf("数据行需为数组")
		}
		line := make([]string, len(lineAny))
		for i, x := range lineAny {
			line[i] = fmt.Sprint(x)
		}
		matrix = append(matrix, line)
	}
	return rowsFromMatrix(headers, matrix), nil
}

func normalizeJSONValue(v any) any {
	switch x := v.(type) {
	case nil:
		return ""
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return i
		}
		if f, err := x.Float64(); err == nil {
			return f
		}
		return x.String()
	case float64, bool, string:
		return x
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func parseDelimited(data []byte, format string) (*ParsedTable, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("文件不是合法 UTF-8，请另存为 UTF-8 后再上传")
	}
	var delim rune = ','
	switch format {
	case "tsv":
		delim = '\t'
	case "txt":
		delim = guessDelim(data)
	case "csv":
		delim = guessDelim(data)
		if delim == 0 {
			delim = ','
		}
	}
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = delim
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("分隔文本解析失败: %v", err)
	}
	if len(records) < 1 {
		return nil, fmt.Errorf("文件无内容")
	}
	headers := records[0]
	var body [][]string
	if len(records) > 1 {
		body = records[1:]
	}
	t := rowsFromMatrix(headers, body)
	if format == "txt" {
		if delim == '\t' {
			t.Format = "tsv"
		} else {
			t.Format = "csv"
		}
	}
	return t, nil
}

func guessDelim(data []byte) rune {
	sample := data
	if len(sample) > 4096 {
		sample = sample[:4096]
	}
	line := sample
	if i := bytes.IndexByte(sample, '\n'); i >= 0 {
		line = sample[:i]
	}
	counts := map[rune]int{',': 0, '\t': 0, ';': 0}
	for _, r := range string(line) {
		if _, ok := counts[r]; ok {
			counts[r]++
		}
	}
	best := ','
	bestN := -1
	for d, n := range counts {
		if n > bestN {
			bestN = n
			best = d
		}
	}
	if bestN <= 0 {
		return ','
	}
	return best
}

func parseExcel(data []byte) (*ParsedTable, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("Excel 打开失败: %v", err)
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("Excel 无工作表")
	}
	var rows [][]string
	var sheetName string
	for _, name := range sheets {
		all, err := f.GetRows(name)
		if err != nil {
			continue
		}
		if len(all) > 0 {
			rows = all
			sheetName = name
			break
		}
	}
	if sheetName == "" || len(rows) == 0 {
		return nil, fmt.Errorf("Excel 无数据行")
	}
	headers := rows[0]
	var body [][]string
	if len(rows) > 1 {
		body = rows[1:]
	}
	return rowsFromMatrix(headers, body), nil
}

func inferTypes(t *ParsedTable) {
	for _, col := range t.Columns {
		allNum, allBool, anyNonEmpty := true, true, false
		for _, row := range t.Rows {
			v := row[col.Key]
			s := strings.TrimSpace(fmt.Sprint(v))
			if s == "" || v == nil {
				continue
			}
			anyNonEmpty = true
			if _, err := strconv.ParseFloat(s, 64); err != nil {
				allNum = false
			}
			ls := strings.ToLower(s)
			if ls != "true" && ls != "false" && ls != "1" && ls != "0" {
				allBool = false
			}
		}
		typ := "string"
		if anyNonEmpty && allBool {
			typ = "bool"
		} else if anyNonEmpty && allNum {
			typ = "number"
			for _, row := range t.Rows {
				s := strings.TrimSpace(fmt.Sprint(row[col.Key]))
				if s == "" {
					continue
				}
				if f, err := strconv.ParseFloat(s, 64); err == nil {
					row[col.Key] = f
				}
			}
		}
		for i := range t.Columns {
			if t.Columns[i].Key == col.Key {
				t.Columns[i].Type = typ
			}
		}
	}
}

// ReadAll for tests / helpers
func ReadAllLimited(r io.Reader, limit int) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, int64(limit)+1))
}
