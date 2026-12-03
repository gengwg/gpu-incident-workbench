package incident

import "time"

type EvidenceState string

const (
	StateReported EvidenceState = "reported"
	StateAbsent   EvidenceState = "absent"
	StateUnknown  EvidenceState = "unknown"
)

type Evidence struct {
	Kind       string        `json:"kind"`
	State      EvidenceState `json:"state"`
	Value      string        `json:"value,omitempty"`
	ObservedAt time.Time     `json:"observedAt"`
	Source     string        `json:"source"`
	Error      string        `json:"error,omitempty"`
}

type Note struct {
	Author      string    `json:"author"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"createdAt"`
	SystemOwned bool      `json:"systemOwned"`
}

type LinkedRecord struct {
	System   string `json:"system"`
	TicketID string `json:"ticketId"`
	State    string `json:"state"`
	Owner    string `json:"owner,omitempty"`
	URL      string `json:"url,omitempty"`
	Notes    []Note `json:"notes,omitempty"`
}

type Pod struct {
	Namespace    string `json:"namespace"`
	Name         string `json:"name"`
	WorkloadKind string `json:"workloadKind"`
	WorkloadName string `json:"workloadName"`
}

type RelatedEvidence struct {
	Title      string    `json:"title"`
	Detail     string    `json:"detail"`
	ObservedAt time.Time `json:"observedAt"`
	Source     string    `json:"source"`
	Error      string    `json:"error,omitempty"`
}

type Link struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

type Incident struct {
	ID              string            `json:"id"`
	Title           string            `json:"title"`
	Fleet           string            `json:"fleet"`
	NodeHint        string            `json:"nodeHint"`
	GPUId           string            `json:"gpuId"`
	Summary         string            `json:"summary,omitempty"`
	Owner           string            `json:"owner,omitempty"`
	Assignees       []string          `json:"assignees,omitempty"`
	Evidence        []Evidence        `json:"evidence"`
	Coverage        []Coverage        `json:"coverage,omitempty"`
	LinkedRecord    *LinkedRecord     `json:"linkedRecord,omitempty"`
	Pods            []Pod             `json:"pods,omitempty"`
	RelatedEvidence []RelatedEvidence `json:"relatedEvidence,omitempty"`
	Links           []Link            `json:"links,omitempty"`
}

type Coverage struct {
	Source  string `json:"source"`
	Covered bool   `json:"covered"`
	Detail  string `json:"detail"`
}

type Bundle struct {
	SchemaVersion int        `json:"schemaVersion"`
	GeneratedAt   time.Time  `json:"generatedAt"`
	Incidents     []Incident `json:"incidents"`
	Coverage      []Coverage `json:"coverage"`
}

func (b *Bundle) Find(id string) (Incident, bool) {
	for _, item := range b.Incidents {
		if item.ID == id {
			return item, true
		}
	}
	return Incident{}, false
}
