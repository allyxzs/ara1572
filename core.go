package main

import (
	"fmt"
	"sort"
)

type Item struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Level    int    `json:"level"`
	Status   string `json:"status"`
	Evidence int    `json:"evidence"`
}

type Step struct {
	Name   string `json:"name"`
	Action string `json:"action"`
}

type Summary struct {
	Agent        string         `json:"agent"`
	Date         string         `json:"date"`
	Count        int            `json:"count"`
	ReadinessPct int            `json:"readiness_pct"`
	UrgentCount  int            `json:"urgent_count"`
	Urgent       []string       `json:"urgent"`
	EvidenceGaps []string       `json:"evidence_gaps"`
	AvgLevel     float64        `json:"avg_level"`
	ByKind       map[string]int `json:"by_kind"`
	ByStatus     map[string]int `json:"by_status"`
	Items        []Item         `json:"items"`
	NextSteps    []Step         `json:"next_steps"`
}

var kinds = map[string]bool{"land": true, "consultation": true, "health": true, "education": true, "language": true}
var buckets = map[string]string{"known": "done", "partial": "progress", "unknown": "open"}

func action(it Item) string {
	bucket := buckets[it.Status]
	switch {
	case bucket == "done":
		return "keep_record"
	case it.Level >= 4 && it.Evidence == 0:
		return "collect_evidence"
	case it.Level >= 4:
		return "escalate"
	case it.Evidence == 0:
		return "collect_evidence"
	case bucket == "progress":
		return "follow_up"
	default:
		return "start"
	}
}

// Analyze scores readiness/urgency and builds the next-steps checklist.
func Analyze(items []Item) (Summary, error) {
	if len(items) == 0 {
		return Summary{}, fmt.Errorf("no items")
	}
	for _, it := range items {
		if it.Name == "" {
			return Summary{}, fmt.Errorf("item without name")
		}
		if !kinds[it.Kind] {
			return Summary{}, fmt.Errorf("unknown kind: %s", it.Kind)
		}
		if _, ok := buckets[it.Status]; !ok {
			return Summary{}, fmt.Errorf("unknown status: %s", it.Status)
		}
		if it.Level < 1 || it.Level > 5 {
			return Summary{}, fmt.Errorf("level must be 1-5")
		}
		if it.Evidence < 0 {
			return Summary{}, fmt.Errorf("negative evidence")
		}
	}
	ordered := append([]Item(nil), items...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Level != ordered[j].Level {
			return ordered[i].Level > ordered[j].Level
		}
		return ordered[i].Name < ordered[j].Name
	})
	s := Summary{Agent: "ara1572", Date: "2026-12-18", Count: len(items),
		Urgent: []string{}, EvidenceGaps: []string{}, NextSteps: []Step{},
		ByKind: map[string]int{}, ByStatus: map[string]int{}, Items: ordered}
	done, prog, total := 0, 0, 0
	for _, it := range ordered {
		s.ByKind[it.Kind]++
		s.ByStatus[it.Status]++
		total += it.Level
		switch buckets[it.Status] {
		case "done":
			done++
		case "progress":
			prog++
		}
		if it.Level >= 4 && buckets[it.Status] != "done" {
			s.Urgent = append(s.Urgent, it.Name)
		}
		if it.Evidence == 0 && buckets[it.Status] != "done" {
			s.EvidenceGaps = append(s.EvidenceGaps, it.Name)
		}
		if buckets[it.Status] != "done" {
			s.NextSteps = append(s.NextSteps, Step{Name: it.Name, Action: action(it)})
		}
	}
	s.ReadinessPct = int((float64(done)+0.5*float64(prog))/float64(len(items))*100 + 0.5)
	s.UrgentCount = len(s.Urgent)
	s.AvgLevel = float64(int(float64(total)/float64(len(items))*100+0.5)) / 100
	return s, nil
}

func DemoItems() []Item {
	return []Item{
		{Name: "Demarcation stages overview", Kind: "land", Level: 5, Status: "partial", Evidence: 3},
		{Name: "Consultation protocol basics", Kind: "consultation", Level: 5, Status: "unknown", Evidence: 0},
		{Name: "Differentiated health care", Kind: "health", Level: 4, Status: "partial", Evidence: 2},
		{Name: "Intercultural education rights", Kind: "education", Level: 3, Status: "known", Evidence: 4},
		{Name: "Language revitalization support", Kind: "language", Level: 3, Status: "partial", Evidence: 1},
		{Name: "Territory protection against invasion", Kind: "land", Level: 5, Status: "unknown", Evidence: 1},
	}
}
