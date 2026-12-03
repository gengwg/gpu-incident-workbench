package incident_test

import (
	"strings"
	"testing"
	"time"

	"gpu-incident-workbench/internal/incident"
)

func validBundle() incident.Bundle {
	observed := time.Date(2026, 12, 1, 6, 0, 0, 0, time.UTC)
	return incident.Bundle{
		SchemaVersion: 1,
		GeneratedAt:   observed,
		Coverage:      []incident.Coverage{{Source: "telemetry.example", Covered: true, Detail: "query completed"}},
		Incidents: []incident.Incident{{
			ID: "incident-example-001", Title: "Synthetic XID investigation", Fleet: "example-fleet-a",
			NodeHint: "example-node-a", GPUId: "5", Summary: "Synthetic <b>summary</b>",
			Owner: "example-owner", Assignees: []string{"example-oncall-a", "example-oncall-b"},
			Evidence: []incident.Evidence{{
				Kind: "xid", State: incident.StateReported, Value: "79", ObservedAt: observed, Source: "telemetry.example",
			}},
			LinkedRecord: &incident.LinkedRecord{
				System: "issue-store", TicketID: "INC-1001", State: "in progress", Owner: "example-owner",
				URL:   "https://issues.example/incidents/1001",
				Notes: []incident.Note{{Author: "example-owner", Body: "Synthetic note", CreatedAt: observed}},
			},
			Pods: []incident.Pod{{Namespace: "example-ns", Name: "example-pod", WorkloadKind: "Deployment", WorkloadName: "example-workload"}},
			RelatedEvidence: []incident.RelatedEvidence{{
				Title: "Previous synthetic observation", Detail: "Previous detail", ObservedAt: observed, Source: "telemetry.example",
			}},
			Links: []incident.Link{{Kind: "runbook", Title: "Synthetic runbook", URL: "https://runbooks.example/gpu"}},
		}},
	}
}

func TestValidateAcceptsValidBundle(t *testing.T) {
	if err := incident.Validate(validBundle()); err != nil {
		t.Fatalf("valid bundle rejected: %v", err)
	}
}

func TestValidateRejectsInvalidBundles(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*incident.Bundle)
	}{
		{"schema version", func(b *incident.Bundle) { b.SchemaVersion = 2 }},
		{"generated time", func(b *incident.Bundle) { b.GeneratedAt = time.Time{} }},
		{"no incidents", func(b *incident.Bundle) { b.Incidents = nil }},
		{"missing incident ID", func(b *incident.Bundle) { b.Incidents[0].ID = "" }},
		{"missing title", func(b *incident.Bundle) { b.Incidents[0].Title = " " }},
		{"missing fleet", func(b *incident.Bundle) { b.Incidents[0].Fleet = "" }},
		{"missing node", func(b *incident.Bundle) { b.Incidents[0].NodeHint = "" }},
		{"missing GPU", func(b *incident.Bundle) { b.Incidents[0].GPUId = "" }},
		{"empty assignee", func(b *incident.Bundle) { b.Incidents[0].Assignees[0] = " " }},
		{"duplicate incident", func(b *incident.Bundle) { b.Incidents = append(b.Incidents, b.Incidents[0]) }},
		{"evidence state", func(b *incident.Bundle) { b.Incidents[0].Evidence[0].State = "healthy" }},
		{"reported missing value", func(b *incident.Bundle) { b.Incidents[0].Evidence[0].Value = "" }},
		{"reported with error", func(b *incident.Bundle) { b.Incidents[0].Evidence[0].Error = "failed" }},
		{"absent with value", func(b *incident.Bundle) { b.Incidents[0].Evidence[0].State = incident.StateAbsent }},
		{"unknown without error", func(b *incident.Bundle) {
			b.Incidents[0].Evidence[0].State = incident.StateUnknown
			b.Incidents[0].Evidence[0].Value = ""
		}},
		{"evidence kind", func(b *incident.Bundle) { b.Incidents[0].Evidence[0].Kind = "" }},
		{"duplicate evidence kind", func(b *incident.Bundle) {
			b.Incidents[0].Evidence = append(b.Incidents[0].Evidence, b.Incidents[0].Evidence[0])
		}},
		{"evidence source", func(b *incident.Bundle) { b.Incidents[0].Evidence[0].Source = "" }},
		{"evidence time", func(b *incident.Bundle) { b.Incidents[0].Evidence[0].ObservedAt = time.Time{} }},
		{"linked system", func(b *incident.Bundle) { b.Incidents[0].LinkedRecord.System = "" }},
		{"linked ticket", func(b *incident.Bundle) { b.Incidents[0].LinkedRecord.TicketID = "" }},
		{"linked state", func(b *incident.Bundle) { b.Incidents[0].LinkedRecord.State = "" }},
		{"note author", func(b *incident.Bundle) { b.Incidents[0].LinkedRecord.Notes[0].Author = "" }},
		{"note body", func(b *incident.Bundle) { b.Incidents[0].LinkedRecord.Notes[0].Body = "" }},
		{"note time", func(b *incident.Bundle) { b.Incidents[0].LinkedRecord.Notes[0].CreatedAt = time.Time{} }},
		{"pod namespace", func(b *incident.Bundle) { b.Incidents[0].Pods[0].Namespace = "" }},
		{"pod name", func(b *incident.Bundle) { b.Incidents[0].Pods[0].Name = "" }},
		{"workload kind", func(b *incident.Bundle) { b.Incidents[0].Pods[0].WorkloadKind = "" }},
		{"workload name", func(b *incident.Bundle) { b.Incidents[0].Pods[0].WorkloadName = "" }},
		{"related title", func(b *incident.Bundle) { b.Incidents[0].RelatedEvidence[0].Title = "" }},
		{"related detail", func(b *incident.Bundle) { b.Incidents[0].RelatedEvidence[0].Detail = "" }},
		{"related source", func(b *incident.Bundle) { b.Incidents[0].RelatedEvidence[0].Source = "" }},
		{"related time", func(b *incident.Bundle) { b.Incidents[0].RelatedEvidence[0].ObservedAt = time.Time{} }},
		{"coverage source", func(b *incident.Bundle) { b.Coverage[0].Source = "" }},
		{"duplicate coverage", func(b *incident.Bundle) { b.Coverage = append(b.Coverage, b.Coverage[0]) }},
		{"uncovered detail", func(b *incident.Bundle) {
			b.Coverage[0].Covered = false
			b.Coverage[0].Detail = ""
		}},
		{"link kind", func(b *incident.Bundle) { b.Incidents[0].Links[0].Kind = "unknown" }},
		{"link title", func(b *incident.Bundle) { b.Incidents[0].Links[0].Title = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bundle := validBundle()
			tt.mutate(&bundle)
			if err := incident.Validate(bundle); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestValidateRejectsUnsafeURLs(t *testing.T) {
	for _, value := range []string{
		"http://runbooks.example/gpu",
		"https://user@runbooks.example/gpu",
		"https://runbooks.example/gpu?token=secret",
		"https://runbooks.example/gpu#notes",
		"https://runbooks.example/gpu#",
		"javascript:alert(1)",
		"https:///gpu",
	} {
		t.Run(value, func(t *testing.T) {
			bundle := validBundle()
			bundle.Incidents[0].Links[0].URL = value
			if err := incident.Validate(bundle); err == nil {
				t.Fatal("expected unsafe URL rejection")
			}
		})
	}
}

func TestValidateAllowsEncodedFragmentMarker(t *testing.T) {
	bundle := validBundle()
	bundle.Incidents[0].Links[0].URL = "https://runbooks.example/gpu%23notes"
	if err := incident.Validate(bundle); err != nil {
		t.Fatalf("encoded path data rejected: %v", err)
	}
}

func TestValidateRejectsTooManyIncidents(t *testing.T) {
	bundle := validBundle()
	for i := 0; i < 1000; i++ {
		item := bundle.Incidents[0]
		item.ID = strings.Repeat("x", 1) + time.Now().String() + string(rune(i))
		bundle.Incidents = append(bundle.Incidents, item)
	}
	if err := incident.Validate(bundle); err == nil {
		t.Fatal("expected incident count limit")
	}
}
