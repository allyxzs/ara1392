package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type Record struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Year           int      `json:"year"`
	Type           string   `json:"type"`
	Tags           []string `json:"tags"`
	Checksum       string   `json:"checksum"`
	SizeKB         float64  `json:"size_kb"`
	RetentionYears int      `json:"retention_years"`
	Source         string   `json:"source"`
}

type RecordReport struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Year              int      `json:"year"`
	Type              string   `json:"type"`
	Tags              []string `json:"tags"`
	CompletenessPct   float64  `json:"completeness_pct"`
	FieldsPresent     int      `json:"fields_present"`
	FieldsTotal       int      `json:"fields_total"`
	RiskScore         int      `json:"risk_score"`
	RiskBand          string   `json:"risk_band"`             // low|medium|high|critical
	RetentionExpiry   int      `json:"retention_expiry_year"` // 0 when retention_years is 0
	SizeKB            float64  `json:"size_kb"`
	Source            string   `json:"source"`
	DuplicateID       bool     `json:"duplicate_id"`
	DuplicateChecksum bool     `json:"duplicate_checksum"`
	Issues            []string `json:"issues"`
}

type Summary struct {
	Agent              string         `json:"agent"`
	Date               string         `json:"date"`
	Count              int            `json:"count"`
	Complete           int            `json:"complete"`
	AtRisk             int            `json:"at_risk"` // risk_score >= 50
	Duplicates         int            `json:"duplicates"`
	DuplicateIDs       []string       `json:"duplicate_ids"`
	DuplicateChecksums []string       `json:"duplicate_checksums"`
	TotalKB            float64        `json:"total_kb"`
	MeanCompleteness   float64        `json:"mean_completeness_pct"`
	MeanRisk           float64        `json:"mean_risk_score"`
	IntegrityPct       float64        `json:"integrity_pct"` // 100 - mean risk
	Reports            []RecordReport `json:"reports"`       // sorted by risk desc
}

var fragileTypes = map[string]bool{
	"paper": true, "papel": true, "tape": true, "fita": true, "vhs": true,
	"floppy": true, "disquete": true, "optical": true, "cd": true, "dvd": true,
	"proprietary": true, "proprietario": true, "proprietário": true,
	"binary": true, "binario": true, "binário": true, "flash": true,
	"external_drive": true, "hd_externo": true,
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// RiskBand classifies a 0-100 preservation risk score.
func RiskBand(score int) string {
	switch {
	case score >= 75:
		return "critical"
	case score >= 50:
		return "high"
	case score >= 25:
		return "medium"
	default:
		return "low"
	}
}

// sourceCount counts distinct sources separated by , ; + or /.
func sourceCount(source string) int {
	n := 0
	for _, part := range strings.FieldsFunc(source, func(r rune) bool {
		return r == ',' || r == ';' || r == '+' || r == '/'
	}) {
		if strings.TrimSpace(part) != "" {
			n++
		}
	}
	return n
}

func fieldsPresent(r Record) int {
	n := 0
	if strings.TrimSpace(r.ID) != "" {
		n++
	}
	if strings.TrimSpace(r.Title) != "" {
		n++
	}
	if r.Year != 0 {
		n++
	}
	if strings.TrimSpace(r.Type) != "" {
		n++
	}
	if len(r.Tags) > 0 {
		n++
	}
	if strings.TrimSpace(r.Checksum) != "" {
		n++
	}
	if r.SizeKB > 0 {
		n++
	}
	if r.RetentionYears > 0 {
		n++
	}
	if strings.TrimSpace(r.Source) != "" {
		n++
	}
	return n
}

const fieldsTotal = 9
const referenceYear = 2026

// Archive analyzes metadata of possible-futures records supplied by the user.
// Risk: no checksum +30, no source +25 (single source +15), fragile type +20,
// no tags +15, no retention +10; capped at 100.
func Archive(records []Record) (Summary, error) {
	if len(records) == 0 {
		return Summary{}, fmt.Errorf("no records: provide at least one record")
	}
	idCount := map[string]int{}
	sumCount := map[string]int{}
	for i, r := range records {
		if strings.TrimSpace(r.ID) == "" {
			return Summary{}, fmt.Errorf("record %d: missing id", i)
		}
		if strings.TrimSpace(r.Title) == "" {
			return Summary{}, fmt.Errorf("record %s: missing title", r.ID)
		}
		if r.Year < 1900 || r.Year > 2200 {
			return Summary{}, fmt.Errorf("record %s: invalid year %d (expected 1900-2200)", r.ID, r.Year)
		}
		if r.SizeKB < 0 {
			return Summary{}, fmt.Errorf("record %s: negative size_kb", r.ID)
		}
		if r.RetentionYears < 0 {
			return Summary{}, fmt.Errorf("record %s: negative retention_years", r.ID)
		}
		idCount[r.ID]++
		if c := strings.TrimSpace(r.Checksum); c != "" {
			sumCount[c]++
		}
	}
	s := Summary{Agent: "ara1392", Date: "2026-12-17", Count: len(records),
		DuplicateIDs: []string{}, DuplicateChecksums: []string{}}
	for id, n := range idCount {
		if n > 1 {
			s.DuplicateIDs = append(s.DuplicateIDs, id)
		}
	}
	for c, n := range sumCount {
		if n > 1 {
			s.DuplicateChecksums = append(s.DuplicateChecksums, c)
		}
	}
	sort.Strings(s.DuplicateIDs)
	sort.Strings(s.DuplicateChecksums)

	var compSum, riskSum float64
	for _, r := range records {
		present := fieldsPresent(r)
		comp := round1(float64(present) / fieldsTotal * 100)
		risk := 0
		issues := []string{}
		if strings.TrimSpace(r.Checksum) == "" {
			risk += 30
			issues = append(issues, "missing_checksum")
		}
		switch sourceCount(r.Source) {
		case 0:
			risk += 25
			issues = append(issues, "missing_source")
		case 1:
			risk += 15
			issues = append(issues, "single_source")
		}
		if fragileTypes[strings.ToLower(strings.TrimSpace(r.Type))] {
			risk += 20
			issues = append(issues, "fragile_type")
		}
		if len(r.Tags) == 0 {
			risk += 15
			issues = append(issues, "missing_tags")
		}
		expiry := 0
		if r.RetentionYears > 0 {
			expiry = r.Year + r.RetentionYears
			if expiry <= referenceYear {
				issues = append(issues, "retention_expired")
			}
		} else {
			risk += 10
			issues = append(issues, "missing_retention")
		}
		if strings.TrimSpace(r.Type) == "" {
			issues = append(issues, "missing_type")
		}
		dupID := idCount[r.ID] > 1
		dupSum := strings.TrimSpace(r.Checksum) != "" && sumCount[strings.TrimSpace(r.Checksum)] > 1
		if dupID {
			issues = append(issues, "duplicate_id")
		}
		if dupSum {
			issues = append(issues, "duplicate_checksum")
		}
		if present < fieldsTotal {
			issues = append(issues, "incomplete_metadata")
		}
		if risk > 100 {
			risk = 100
		}
		tags := r.Tags
		if tags == nil {
			tags = []string{}
		}
		rep := RecordReport{ID: r.ID, Title: r.Title, Year: r.Year, Type: r.Type, Tags: tags,
			CompletenessPct: comp, FieldsPresent: present, FieldsTotal: fieldsTotal,
			RiskScore: risk, RiskBand: RiskBand(risk), RetentionExpiry: expiry,
			SizeKB: r.SizeKB, Source: r.Source, DuplicateID: dupID, DuplicateChecksum: dupSum,
			Issues: issues}
		s.Reports = append(s.Reports, rep)
		if present == fieldsTotal {
			s.Complete++
		}
		if risk >= 50 {
			s.AtRisk++
		}
		if dupID || dupSum {
			s.Duplicates++
		}
		s.TotalKB += r.SizeKB
		compSum += comp
		riskSum += float64(risk)
	}
	s.TotalKB = round1(s.TotalKB)
	s.MeanCompleteness = round1(compSum / float64(len(records)))
	s.MeanRisk = round1(riskSum / float64(len(records)))
	s.IntegrityPct = round1(100 - s.MeanRisk)
	sort.SliceStable(s.Reports, func(i, j int) bool {
		if s.Reports[i].RiskScore != s.Reports[j].RiskScore {
			return s.Reports[i].RiskScore > s.Reports[j].RiskScore
		}
		if s.Reports[i].CompletenessPct != s.Reports[j].CompletenessPct {
			return s.Reports[i].CompletenessPct < s.Reports[j].CompletenessPct
		}
		return s.Reports[i].ID < s.Reports[j].ID
	})
	return s, nil
}

// DemoRecords are fixed fictional records (reference date 2026-12-17).
func DemoRecords() []Record {
	return []Record{
		{ID: "FUT-2035-01", Title: "Coastal cities 2035 scenario", Year: 2026, Type: "pdf",
			Tags: []string{"climate", "cities"}, Checksum: "sha256:aa01", SizeKB: 4820,
			RetentionYears: 25, Source: "archive-a, archive-b"},
		{ID: "FUT-2040-02", Title: "Orbital habitats workshop notes", Year: 2025, Type: "paper",
			Tags: []string{}, Checksum: "", SizeKB: 0, RetentionYears: 0, Source: ""},
		{ID: "FUT-2030-03", Title: "River basin futures map", Year: 2024, Type: "svg",
			Tags: []string{"water", "maps"}, Checksum: "sha256:bb02", SizeKB: 640,
			RetentionYears: 10, Source: "field-team"},
		{ID: "FUT-2050-04", Title: "Longevity economies brief", Year: 2026, Type: "markdown",
			Tags: []string{"health", "economy"}, Checksum: "sha256:cc03", SizeKB: 128,
			RetentionYears: 50, Source: "lab-x + library-y"},
		{ID: "FUT-2035-05", Title: "Coastal cities 2035 (copy)", Year: 2026, Type: "pdf",
			Tags: []string{"climate"}, Checksum: "sha256:aa01", SizeKB: 4820,
			RetentionYears: 25, Source: "archive-a, archive-b"},
		{ID: "FUT-2028-06", Title: "Neighborhood energy diaries", Year: 2023, Type: "tape",
			Tags: []string{"energy"}, Checksum: "", SizeKB: 92000,
			RetentionYears: 2, Source: "community-box"},
	}
}
