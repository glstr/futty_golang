package datadisplay

import (
	"testing"
)

func TestParseJSONObjects(t *testing.T) {
	raw := []byte(`[{"name":"a","n":1},{"name":"b","n":2}]`)
	tb, err := ParseBytes("a.json", "application/json", raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(tb.Rows) != 2 || len(tb.Columns) != 2 {
		t.Fatalf("got cols=%d rows=%d", len(tb.Columns), len(tb.Rows))
	}
}

func TestParseCSV(t *testing.T) {
	raw := []byte("name,score\nalice,10\nbob,20\n")
	tb, err := ParseBytes("a.csv", "text/csv", raw)
	if err != nil {
		t.Fatal(err)
	}
	if tb.Columns[0].Key != "name" || len(tb.Rows) != 2 {
		t.Fatalf("%+v", tb)
	}
}

func TestParseTSV(t *testing.T) {
	raw := []byte("a\tb\n1\t2\n")
	tb, err := ParseBytes("a.tsv", "", raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(tb.Rows) != 1 || tb.Rows[0]["a"] != "1" {
		t.Fatalf("%+v", tb.Rows)
	}
}

func TestBadJSON(t *testing.T) {
	_, err := ParseBytes("a.json", "", []byte("not-json"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestEmptyRejected(t *testing.T) {
	_, err := ParseBytes("a.csv", "", []byte{})
	if err == nil {
		t.Fatal("expected error")
	}
}
