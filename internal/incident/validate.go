package incident

import (
	"fmt"
	"net/url"
	"strings"
)

const MaxIncidents = 1000

func Validate(bundle Bundle) error {
	if bundle.SchemaVersion != 1 {
		return fmt.Errorf("schemaVersion must be 1")
	}
	if bundle.GeneratedAt.IsZero() {
		return fmt.Errorf("generatedAt is required")
	}
	if len(bundle.Incidents) == 0 || len(bundle.Incidents) > MaxIncidents {
		return fmt.Errorf("incidents must contain 1 to %d records", MaxIncidents)
	}
	incidentIDs := make(map[string]struct{}, len(bundle.Incidents))
	for index, item := range bundle.Incidents {
		if err := validateIncident(item); err != nil {
			return fmt.Errorf("incidents[%d]: %w", index, err)
		}
		if _, exists := incidentIDs[item.ID]; exists {
			return fmt.Errorf("incidents[%d]: duplicate id %q", index, item.ID)
		}
		incidentIDs[item.ID] = struct{}{}
	}
	if err := validateCoverage(bundle.Coverage); err != nil {
		return err
	}
	return nil
}

func validateCoverage(items []Coverage) error {
	sources := make(map[string]struct{}, len(items))
	for index, coverage := range items {
		if strings.TrimSpace(coverage.Source) == "" || strings.TrimSpace(coverage.Detail) == "" {
			return fmt.Errorf("coverage[%d]: source and detail are required", index)
		}
		if _, exists := sources[coverage.Source]; exists {
			return fmt.Errorf("coverage[%d]: duplicate source %q", index, coverage.Source)
		}
		sources[coverage.Source] = struct{}{}
	}
	return nil
}

func validateIncident(item Incident) error {
	for field, value := range map[string]string{
		"id": item.ID, "title": item.Title, "fleet": item.Fleet, "nodeHint": item.NodeHint, "gpuId": item.GPUId,
	} {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s is required", field)
		}
	}
	for _, assignee := range item.Assignees {
		if strings.TrimSpace(assignee) == "" {
			return fmt.Errorf("assignees cannot contain empty values")
		}
	}
	kinds := make(map[string]struct{}, len(item.Evidence))
	if err := validateCoverage(item.Coverage); err != nil {
		return fmt.Errorf("coverage: %w", err)
	}
	for index, evidence := range item.Evidence {
		if strings.TrimSpace(evidence.Kind) == "" || strings.TrimSpace(evidence.Source) == "" || evidence.ObservedAt.IsZero() {
			return fmt.Errorf("evidence[%d]: kind, source and observedAt are required", index)
		}
		if _, exists := kinds[evidence.Kind]; exists {
			return fmt.Errorf("evidence[%d]: duplicate kind %q", index, evidence.Kind)
		}
		kinds[evidence.Kind] = struct{}{}
		hasValue := strings.TrimSpace(evidence.Value) != ""
		hasError := strings.TrimSpace(evidence.Error) != ""
		switch evidence.State {
		case StateReported:
			if !hasValue || hasError {
				return fmt.Errorf("evidence[%d]: reported requires a value and no error", index)
			}
		case StateAbsent:
			if hasValue || hasError {
				return fmt.Errorf("evidence[%d]: absent cannot have a value or error", index)
			}
		case StateUnknown:
			if hasValue || !hasError {
				return fmt.Errorf("evidence[%d]: unknown requires an error and no value", index)
			}
		default:
			return fmt.Errorf("evidence[%d]: invalid state %q", index, evidence.State)
		}
	}
	if item.LinkedRecord != nil {
		record := item.LinkedRecord
		if strings.TrimSpace(record.System) == "" || strings.TrimSpace(record.TicketID) == "" || strings.TrimSpace(record.State) == "" {
			return fmt.Errorf("linkedRecord: system, ticketId and state are required")
		}
		if record.URL != "" {
			if err := validateExternalURL(record.URL); err != nil {
				return fmt.Errorf("linkedRecord.url: %w", err)
			}
		}
		for index, note := range record.Notes {
			if strings.TrimSpace(note.Author) == "" || strings.TrimSpace(note.Body) == "" || note.CreatedAt.IsZero() {
				return fmt.Errorf("linkedRecord.notes[%d]: author, body and createdAt are required", index)
			}
		}
	}
	for index, pod := range item.Pods {
		if strings.TrimSpace(pod.Namespace) == "" || strings.TrimSpace(pod.Name) == "" ||
			strings.TrimSpace(pod.WorkloadKind) == "" || strings.TrimSpace(pod.WorkloadName) == "" {
			return fmt.Errorf("pods[%d]: namespace, name, workloadKind and workloadName are required", index)
		}
	}
	for index, related := range item.RelatedEvidence {
		if strings.TrimSpace(related.Title) == "" || strings.TrimSpace(related.Detail) == "" ||
			strings.TrimSpace(related.Source) == "" || related.ObservedAt.IsZero() {
			return fmt.Errorf("relatedEvidence[%d]: title, detail, source and observedAt are required", index)
		}
	}
	for index, link := range item.Links {
		switch link.Kind {
		case "runbook", "postmortem", "external_case":
		default:
			return fmt.Errorf("links[%d]: invalid kind %q", index, link.Kind)
		}
		if strings.TrimSpace(link.Title) == "" {
			return fmt.Errorf("links[%d]: title is required", index)
		}
		if err := validateExternalURL(link.URL); err != nil {
			return fmt.Errorf("links[%d].url: %w", index, err)
		}
	}
	return nil
}

func validateExternalURL(value string) error {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil ||
		parsed.RawQuery != "" || parsed.ForceQuery || strings.Contains(value, "#") || parsed.Opaque != "" {
		return fmt.Errorf("must be HTTPS without credentials, query or fragment")
	}
	return nil
}
