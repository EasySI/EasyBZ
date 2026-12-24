package session

import (
	"sort"

	"github.com/EasySI/EasyBZ/internal/domain"
)

// LabelCount is the number of annotations using one label.
type LabelCount struct {
	Name  string
	Count int
}

// Stats is the aggregate derived from every record in the session.
type Stats struct {
	Total      int
	Done       int
	InProgress int
	Unlabeled  int
	Skipped    int

	Annotations int
	EmptyDone   int // images marked done but carrying no annotations
	Labels      []LabelCount
}

// Compute returns aggregate statistics for the session. The result is cached
// and only rebuilt after a mutation invalidates it, so callers may ask every
// frame without re-scanning every record.
func (s *Session) Compute() Stats {
	if s.statsValid {
		return s.stats
	}
	s.stats = s.computeStats()
	s.statsValid = true
	return s.stats
}

// computeStats aggregates the whole session.
func (s *Session) computeStats() Stats {
	st := Stats{Total: len(s.Records)}
	byLabel := map[string]int{}
	for _, rec := range s.Records {
		switch rec.Status {
		case domain.StatusDone:
			st.Done++
			if len(rec.Annotations) == 0 {
				st.EmptyDone++
			}
		case domain.StatusInProgress:
			st.InProgress++
		case domain.StatusSkipped:
			st.Skipped++
		default:
			st.Unlabeled++
		}
		st.Annotations += len(rec.Annotations)
		seen := map[string]bool{}
		for _, a := range rec.Annotations {
			if !seen[a.Label] {
				byLabel[a.Label] += 1
				seen[a.Label] = true
			}
		}
	}
	for name, n := range byLabel {
		st.Labels = append(st.Labels, LabelCount{Name: name, Count: n})
	}
	sort.Slice(st.Labels, func(i, j int) bool {
		if st.Labels[i].Count == st.Labels[j].Count {
			return st.Labels[i].Name < st.Labels[j].Name
		}
		return st.Labels[i].Count > st.Labels[j].Count
	})
	return st
}

// DoneRatio returns the fraction of images marked done.
func (s Stats) DoneRatio() float64 {
	if s.Total == 0 {
		return 0
	}
	return float64(s.Done) / float64(s.Total)
}

// AvgPerImage returns the mean annotation count per image.
func (s Stats) AvgPerImage() float64 {
	if s.Total == 0 {
		return 0
	}
	return float64(s.Annotations) / float64(s.Total)
}
