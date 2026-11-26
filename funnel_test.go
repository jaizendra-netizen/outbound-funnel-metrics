package main

import (
	"bytes"
	"strings"
	"testing"
)

const csvIn = "campaign,signals,leads,contacted,replies,positive_replies,meetings\na,400,120,100,12,5,3\nb,250,80,60,6,2,1\nz,0,0,0,0,0,0\n"

func TestReadAndTotal(t *testing.T) {
	rows, err := ReadCSV(strings.NewReader(csvIn))
	if err != nil || len(rows) != 3 {
		t.Fatalf("%v %d", err, len(rows))
	}
	tot := Total(rows)
	want := []int{650, 200, 160, 18, 7, 4}
	for i, w := range want {
		if tot.Counts[i] != w {
			t.Fatalf("stage %s: got %d want %d", Stages[i], tot.Counts[i], w)
		}
	}
}

func TestRates(t *testing.T) {
	rows, _ := ReadCSV(strings.NewReader(csvIn))
	rs := Rates(rows[0])
	got := []string{}
	for _, r := range rs {
		got = append(got, Pct(r))
	}
	if strings.Join(got, " ") != "30.0% 83.3% 12.0% 41.7% 60.0% 0.8%" {
		t.Fatalf("got %v", got)
	}
	for _, r := range Rates(rows[2]) {
		if Pct(r) != "n/a" {
			t.Fatal("zero denominators must be n/a")
		}
	}
}

func TestColumnOrderAndErrors(t *testing.T) {
	if _, err := ReadCSV(strings.NewReader("Meetings,campaign,signals,leads,contacted,replies,positive_replies\n1,x,1,1,1,1,1\n")); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"campaign,signals\nx,1\n", "campaign,signals,leads,contacted,replies,positive_replies,meetings\nx,1,1,1,1,1,-2\n", "campaign,signals,leads,contacted,replies,positive_replies,meetings\nx,1,1,1,1,1,abc\n", ""} {
		if _, err := ReadCSV(strings.NewReader(bad)); err == nil {
			t.Errorf("expected an error for %q", bad)
		}
	}
}

func TestWarningsAndReport(t *testing.T) {
	rows, _ := ReadCSV(strings.NewReader("campaign,signals,leads,contacted,replies,positive_replies,meetings\nodd,10,20,5,1,1,1\n"))
	if w := Warnings(rows[0]); len(w) != 1 || !strings.Contains(w[0], "leads (20) is larger than signals (10)") {
		t.Fatalf("%v", w)
	}
	var b bytes.Buffer
	if report(&b, rows, true) != 1 || !strings.Contains(b.String(), `"signals_to_leads":2`) {
		t.Fatalf("%s", b.String())
	}
}
