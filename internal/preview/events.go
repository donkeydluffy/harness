package preview

import (
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type evtCard struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Status      string   `json:"status"`
	Publishers  []string `json:"publishers"`
	Subscribers []string `json:"subscribers"`
	Covers      []string `json:"covers"`
	Domain      []string `json:"domain,omitempty"`
	Channel     string   `json:"channel,omitempty"`
	Delivery    string   `json:"delivery,omitempty"`
	ExemptCycle []string `json:"exemptCycle,omitempty"`
	Signature   string   `json:"signature,omitempty"`
	State       string   `json:"state"`
	Breaking    bool     `json:"breaking"`
	Orphan      bool     `json:"orphan"`
	Diff        []string `json:"diff,omitempty"`
}

type evtChannelEdge struct {
	EventID    string `json:"eventId"`
	Title      string `json:"title"`
	Publisher  string `json:"publisher"`
	Subscriber string `json:"subscriber"`
	Channel    string `json:"channel,omitempty"`
	Delivery   string `json:"delivery,omitempty"`
}

type eventsView struct {
	Enabled bool             `json:"enabled"`
	Items   []evtCard        `json:"items"`
	Edges   []evtChannelEdge `json:"edges"`
}

// buildEventsView 仅在存在可选产物 docs/architecture/events.md 时启用领域事件视图数据（AC-072-5，ADR-044）。
func buildEventsView(s *workspace.Snapshot, states map[string]approval.Status, pending map[string]approval.Pending, breakingSet map[string]bool) eventsView {
	v := eventsView{Items: []evtCard{}, Edges: []evtChannelEdge{}}
	if s == nil || s.EventsDoc() == nil {
		return v
	}
	v.Enabled = true
	for _, e := range s.Project.ByKind["EVT"] {
		if strings.TrimSpace(e.Fields["Status"]) == "Removed" {
			continue
		}
		sig := ""
		if len(e.Code) > 0 {
			sig = strings.TrimSpace(e.Code[0].Text)
		}
		var diff []string
		if p, ok := pending[e.ID]; ok {
			diff = simpleDiff(p.Before, p.Unit.Text)
		}
		pubs := e.List("Publisher")
		subs := e.List("Subscribers")
		if pubs == nil {
			pubs = []string{}
		}
		if subs == nil {
			subs = []string{}
		}
		covers := e.List("Covers")
		if covers == nil {
			covers = []string{}
		}
		card := evtCard{
			ID:          e.ID,
			Title:       e.Title,
			Status:      e.Fields["Status"],
			Publishers:  pubs,
			Subscribers: subs,
			Covers:      covers,
			Domain:      e.List("Domain"),
			Channel:     strings.TrimSpace(e.Fields["Channel"]),
			Delivery:    strings.TrimSpace(e.Fields["Delivery"]),
			ExemptCycle: e.List("Exempt-Cycle"),
			Signature:   sig,
			State:       stateString(states[e.ID].State),
			Breaking:    breakingSet[e.ID],
			Orphan:      len(subs) == 0,
			Diff:        diff,
		}
		v.Items = append(v.Items, card)
		for _, pub := range pubs {
			if pub == "External" {
				continue
			}
			for _, sub := range subs {
				if sub == "External" {
					continue
				}
				v.Edges = append(v.Edges, evtChannelEdge{
					EventID:    e.ID,
					Title:      e.Title,
					Publisher:  pub,
					Subscriber: sub,
					Channel:    card.Channel,
					Delivery:   card.Delivery,
				})
			}
		}
	}
	sort.Slice(v.Items, func(i, j int) bool { return v.Items[i].ID < v.Items[j].ID })
	sort.Slice(v.Edges, func(i, j int) bool {
		a, b := v.Edges[i], v.Edges[j]
		if a.EventID != b.EventID {
			return a.EventID < b.EventID
		}
		if a.Publisher != b.Publisher {
			return a.Publisher < b.Publisher
		}
		return a.Subscriber < b.Subscriber
	})
	return v
}
