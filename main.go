package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func report(w io.Writer, rows []Row, asJSON bool) int {
	all := append(append([]Row{}, rows...), Total(rows))
	warns := 0
	if asJSON {
		type out struct {
			Campaign string              `json:"campaign"`
			Counts   map[string]int      `json:"counts"`
			Rates    map[string]*float64 `json:"rates"`
		}
		var res []out
		for _, r := range all {
			o := out{r.Campaign, map[string]int{}, map[string]*float64{}}
			for i, s := range Stages {
				o.Counts[s] = r.Counts[i]
			}
			for _, rt := range Rates(r) {
				var v *float64
				if rt.OK {
					x := rt.Value
					v = &x
				}
				o.Rates[rt.From+"_to_"+rt.To] = v
			}
			res = append(res, o)
		}
		json.NewEncoder(w).Encode(res)
	} else {
		fmt.Fprintf(w, "%-18s", "campaign")
		for _, s := range Stages[1:] {
			fmt.Fprintf(w, " %19s", "to "+s)
		}
		fmt.Fprintf(w, " %19s\n", "signals to meetings")
		for _, r := range all {
			fmt.Fprintf(w, "%-18s", r.Campaign)
			for _, rt := range Rates(r) {
				fmt.Fprintf(w, " %19s", Pct(rt))
			}
			fmt.Fprintln(w)
		}
	}
	for _, r := range rows {
		for _, m := range Warnings(r) {
			fmt.Fprintln(os.Stderr, "warning: "+m)
			warns++
		}
	}
	return warns
}

func main() {
	asJSON := flag.Bool("json", false, "print counts and rates as JSON")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: outbound-funnel-metrics [--json] funnel.csv\ncolumns: campaign, "+strings.Join(Stages, ", "))
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	f, err := os.Open(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	defer f.Close()
	rows, err := ReadCSV(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	if report(os.Stdout, rows, *asJSON) > 0 {
		os.Exit(1)
	}
}
