package weightbench

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const caseFile = "../../bench/weighting/cases.json"

func TestTheCaseFileIsSound(t *testing.T) {
	cases, err := Load(caseFile)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) < 60 {
		t.Fatalf("only %d cases; a benchmark this small is mostly noise", len(cases))
	}
	splitCount := map[string]int{}
	weightCount := map[string][4]int{}
	asked := map[string][2]int{}
	var withExamples int
	for _, c := range cases {
		splitCount[c.Split]++
		w := weightCount[c.Split]
		w[c.Weight]++
		weightCount[c.Split] = w
		a := asked[c.Split]
		if c.NeedsQuestions {
			a[1]++
		} else {
			a[0]++
		}
		asked[c.Split] = a
		if len(c.Examples) > 0 {
			withExamples++
		}
	}
	if splitCount[SplitDev] < 40 || splitCount[SplitHoldout] < 20 {
		t.Fatalf("splits: %v", splitCount)
	}
	for _, split := range []string{SplitDev, SplitHoldout} {
		for weight := 1; weight <= 3; weight++ {
			if weightCount[split][weight] < 5 {
				t.Fatalf("%s has only %d cases of weight %d", split, weightCount[split][weight], weight)
			}
		}
		if asked[split][0] < 5 || asked[split][1] < 5 {
			t.Fatalf("%s ask split: %v", split, asked[split])
		}
	}
	if withExamples < 5 {
		t.Fatalf("only %d cases test the person's own examples", withExamples)
	}
}

func TestLoadRefusesBrokenCases(t *testing.T) {
	good := `{"id":"a","split":"dev","today":"2027-01-04","text":"water the plants","weight":1,` +
		`"needs_questions":false,"because":"quick"}`
	cases := []struct {
		name string
		body string
	}{
		{"empty", `[]`},
		{"bad split", strings.Replace(good, `"dev"`, `"train"`, 1)},
		{"bad day", strings.Replace(good, `2027-01-04`, `2027-13-40`, 1)},
		{"bad weight", strings.Replace(good, `"weight":1`, `"weight":4`, 1)},
		{"no reason", strings.Replace(good, `"because":"quick"`, `"because":" "`, 1)},
		{"bad example", strings.Replace(good, `"because":"quick"`, `"because":"quick","examples":[{"title":"x","weight":0}]`, 1)},
		{"unknown field", strings.Replace(good, `"because":"quick"`, `"because":"quick","extra":1`, 1)},
		{"duplicate id", "[" + good + "," + good + "]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "cases.json")
			if err := os.WriteFile(path, []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(path); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

func TestSelectKeepsSplitsApart(t *testing.T) {
	cases := []Case{
		{ID: "a", Split: SplitDev}, {ID: "b", Split: SplitHoldout}, {ID: "c", Split: SplitDev},
	}
	dev, err := Select(cases, SplitDev)
	if err != nil || len(dev) != 2 || dev[0].ID != "a" || dev[1].ID != "c" {
		t.Fatalf("dev: %v %v", dev, err)
	}
	holdout, err := Select(cases, SplitHoldout)
	if err != nil || len(holdout) != 1 || holdout[0].ID != "b" {
		t.Fatalf("holdout: %v %v", holdout, err)
	}
	for _, name := range []string{"", SplitAll} {
		all, err := Select(cases, name)
		if err != nil || len(all) != 3 {
			t.Fatalf("%q: %v %v", name, all, err)
		}
	}
	if _, err := Select(cases, "train"); err == nil {
		t.Fatal("accepted an unknown split")
	}
}
