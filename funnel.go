package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// Stages is the funnel order. A CSV must have a "campaign" column and these columns.
var Stages = []string{"signals", "leads", "contacted", "replies", "positive_replies", "meetings"}

// Row is one campaign (or one period) of stage counts.
type Row struct {
	Campaign string
	Counts   []int
}

// Rate is a conversion between two stages.
type Rate struct {
	From, To string
	Value    float64
	OK       bool // false when the denominator is zero
}

// ReadCSV parses the input. Column order is free; names are case-insensitive.
func ReadCSV(r io.Reader) ([]Row, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	recs, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) < 2 {
		return nil, fmt.Errorf("need a header row and at least one data row")
	}
	idx := map[string]int{}
	for i, h := range recs[0] {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	cc, ok := idx["campaign"]
	if !ok {
		return nil, fmt.Errorf("missing column \"campaign\"")
	}
	for _, s := range Stages {
		if _, ok := idx[s]; !ok {
			return nil, fmt.Errorf("missing column %q (expected: campaign, %s)", s, strings.Join(Stages, ", "))
		}
	}
	var rows []Row
	for n, rec := range recs[1:] {
		row := Row{Campaign: strings.TrimSpace(rec[cc])}
		for _, s := range Stages {
			v, err := strconv.Atoi(strings.TrimSpace(rec[idx[s]]))
			if err != nil || v < 0 {
				return nil, fmt.Errorf("row %d, column %s: %q is not a whole number >= 0", n+2, s, rec[idx[s]])
			}
			row.Counts = append(row.Counts, v)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// Total sums all rows into one.
func Total(rows []Row) Row {
	t := Row{Campaign: "TOTAL", Counts: make([]int, len(Stages))}
	for _, r := range rows {
		for i, c := range r.Counts {
			t.Counts[i] += c
		}
	}
	return t
}

func rate(a, b int, from, to string) Rate {
	if a == 0 {
		return Rate{From: from, To: to}
	}
	return Rate{From: from, To: to, Value: float64(b) / float64(a), OK: true}
}

// Rates returns stage-to-stage conversion plus signals-to-meetings end to end.
func Rates(r Row) []Rate {
	var out []Rate
	for i := 1; i < len(Stages); i++ {
		out = append(out, rate(r.Counts[i-1], r.Counts[i], Stages[i-1], Stages[i]))
	}
	out = append(out, rate(r.Counts[0], r.Counts[len(Stages)-1], Stages[0], Stages[len(Stages)-1]))
	return out
}

// Warnings flags rows whose counts grow down the funnel (usually a data-entry or definition problem).
func Warnings(r Row) []string {
	var w []string
	for i := 1; i < len(Stages); i++ {
		if r.Counts[i] > r.Counts[i-1] {
			w = append(w, fmt.Sprintf("%s: %s (%d) is larger than %s (%d)", r.Campaign, Stages[i], r.Counts[i], Stages[i-1], r.Counts[i-1]))
		}
	}
	return w
}

// Pct formats a rate as a percentage with one decimal, or "n/a".
func Pct(r Rate) string {
	if !r.OK {
		return "n/a"
	}
	return fmt.Sprintf("%.1f%%", math.Round(r.Value*1000)/10)
}
