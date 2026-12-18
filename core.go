package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

const Agent = "ara1628"
const Port = 16280
const Verb = "sessions"
const ScoreUnit = "x"

var FieldKeys = []string{"objective", "eyepiece", "minutes"}

type Item struct {
	Name       string    `json:"name"`
	Group      string    `json:"group"`
	Values     []float64 `json:"values"`
	Score      float64   `json:"score"`
	ClassIndex int       `json:"class_index"`
}

type Summary struct {
	Count       int     `json:"count"`
	Average     float64 `json:"average"`
	Top         string  `json:"top"`
	TopScore    float64 `json:"top_score"`
	Lowest      string  `json:"lowest"`
	LowestScore float64 `json:"lowest_score"`
	TotalThird  float64 `json:"total_third"`
	Groups      int     `json:"groups"`
}

type Result struct {
	Items   []Item          `json:"items"`
	Summary Summary         `json:"summary"`
	Input   json.RawMessage `json:"input,omitempty"`
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func ScoreOf(v []float64) float64 {
	for len(v) < 4 {
		v = append(v, 1)
	}
	return v[0]*v[1]
}

func ClassIndex(score float64) int {
	if score >= 400 {
		return 0
	}
	if score >= 100 {
		return 1
	}
	return 2
}

var classNames = map[string][3]string{
	"en": {"high power", "medium power", "scanning"},
	"pt": {"alta ampliação", "ampliação média", "varredura"},
	"es": {"alto aumento", "aumento medio", "exploración"},
}

func Analyze(input []byte) (*Result, error) {
	var doc struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(input, &doc); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if len(doc.Items) == 0 {
		return nil, fmt.Errorf("no items")
	}
	res := &Result{Input: json.RawMessage(input)}
	groups := map[string]bool{}
	var sum, totalThird float64
	for _, raw := range doc.Items {
		var name, group string
		if err := json.Unmarshal(raw["name"], &name); err != nil || name == "" {
			return nil, fmt.Errorf("item without name")
		}
		_ = json.Unmarshal(raw["group"], &group)
		if group == "" {
			group = "general"
		}
		vals := make([]float64, len(FieldKeys))
		for i, k := range FieldKeys {
			if err := json.Unmarshal(raw[k], &vals[i]); err != nil {
				return nil, fmt.Errorf("item %s: missing numeric field %s", name, k)
			}
		}
		if vals[len(vals)-1] == 0 && (Verb == "cultures" || Verb == "growth") {
			return nil, fmt.Errorf("item %s: days must be > 0", name)
		}
		score := round2(ScoreOf(vals))
		res.Items = append(res.Items, Item{Name: name, Group: group, Values: vals, Score: score, ClassIndex: ClassIndex(score)})
		groups[group] = true
		sum += score
		totalThird += vals[2]
	}
	sorted := append([]Item(nil), res.Items...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Score > sorted[j].Score })
	res.Summary = Summary{
		Count: len(res.Items), Average: round2(sum / float64(len(res.Items))),
		Top: sorted[0].Name, TopScore: sorted[0].Score,
		Lowest: sorted[len(sorted)-1].Name, LowestScore: sorted[len(sorted)-1].Score,
		TotalThird: round2(totalThird), Groups: len(groups),
	}
	return res, nil
}

const DemoJSON = `{"items": [{"name": "Onion cells", "group": "plant", "objective": 40, "eyepiece": 10, "minutes": 25}, {"name": "Pond water", "group": "microbes", "objective": 10, "eyepiece": 10, "minutes": 30}, {"name": "Leaf surface", "group": "plant", "objective": 4, "eyepiece": 10, "minutes": 15}, {"name": "Fabric fibers", "group": "materials", "objective": 20, "eyepiece": 10, "minutes": 10}, {"name": "Crystal slide", "group": "minerals", "objective": 100, "eyepiece": 10, "minutes": 20}]}`

func Demo() *Result {
	res, err := Analyze([]byte(DemoJSON))
	if err != nil {
		panic(err)
	}
	return res
}

func DemoText(lang string) string {
	names := map[string]string{"en": "Microscope Logbook", "pt": "Diário do Microscópio", "es": "Diario del Microscopio"}
	name, ok := names[lang]
	if !ok {
		lang, name = "en", names["en"]
	}
	res := Demo()
	out := fmt.Sprintf("ARA 1628 — %s (demo, 2026-12-18)\n", name)
	for _, it := range res.Items {
		out += fmt.Sprintf("- %-18s %9.2f %-5s %s\n", it.Name, it.Score, ScoreUnit, classNames[lang][it.ClassIndex])
	}
	out += fmt.Sprintf("%d entries · average %.2f · top %s · lowest %s\n", res.Summary.Count, res.Summary.Average, res.Summary.Top, res.Summary.Lowest)
	return out
}
