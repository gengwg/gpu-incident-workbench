package incident_test

import (
	"os"
	"strings"
	"testing"

	"gpu-incident-workbench/internal/incident"
)

func TestLoadSyntheticBundle(t *testing.T) {
	input, err := os.Open("../../examples/incidents.json")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	bundle, err := incident.Load(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(bundle.Incidents) != 3 || len(bundle.Coverage) == 0 {
		t.Fatalf("unexpected bundle: %#v", bundle)
	}
	linked, found := bundle.Find("incident-example-001")
	if !found || linked.LinkedRecord == nil || len(linked.Pods) != 3 || len(linked.Links) != 3 {
		t.Fatalf("linked scenario incomplete: %#v", linked)
	}
	telemetry, found := bundle.Find("incident-example-002")
	if !found || telemetry.LinkedRecord != nil {
		t.Fatalf("telemetry scenario has unexpected link: %#v", telemetry)
	}
	if telemetry.Evidence[0].State != incident.StateReported || telemetry.Evidence[0].Value != "48" {
		t.Fatalf("valid XID was lost: %#v", telemetry.Evidence[0])
	}
	if telemetry.Evidence[1].State != incident.StateUnknown || telemetry.Evidence[1].Error != "query failed" {
		t.Fatalf("failed NVLink is not unknown: %#v", telemetry.Evidence[1])
	}
	if _, found := bundle.Find("does-not-exist"); found {
		t.Fatal("unexpected incident found")
	}
}

func TestLoadRejectsTrailingJSON(t *testing.T) {
	input := strings.NewReader(`{"schemaVersion":1,"generatedAt":"2026-12-01T06:00:00Z","incidents":[]} {}`)
	if _, err := incident.Load(input); err == nil {
		t.Fatal("expected trailing JSON rejection")
	}
}

func TestLoadRejectsOversizedInput(t *testing.T) {
	input := strings.NewReader(strings.Repeat(" ", 1<<20+1))
	if _, err := incident.Load(input); err == nil {
		t.Fatal("expected size limit rejection")
	}
}
