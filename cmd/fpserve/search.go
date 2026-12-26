package main

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/faits-politiques/faits-politiques/internal/sitegen"
)

// maxMatches bounds the results of one search.
const maxMatches = 100

// companyIndex keeps the list of company names, reloaded when it is older than
// the lifetime of a JSON object in the cache.
type companyIndex struct {
	mu     sync.Mutex
	index  *sitegen.CompanyIndex
	loaded time.Time
}

func (s *server) names(r *http.Request) (*sitegen.CompanyIndex, error) {
	s.companies.mu.Lock()
	defer s.companies.mu.Unlock()
	if s.companies.index != nil && time.Since(s.companies.loaded) < s.dataTTL {
		return s.companies.index, nil
	}
	idx, err := sitegen.LoadCompanyIndex(r.Context(), s.src)
	if err != nil {
		return nil, err
	}
	s.companies.index, s.companies.loaded = idx, time.Now()
	return idx, nil
}

// companySearch serves /societe/?q=: a SIREN leads to its page, a name lists
// the companies that match.
func (s *server) companySearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if len(q) > 100 {
		q = q[:100]
	}
	if siren := sitegen.SIRENQuery(q); siren != "" {
		http.Redirect(w, r, s.root+"/societe/"+siren+"/", http.StatusSeeOther)
		return
	}
	var (
		matches []sitegen.CompanyMatch
		more    bool
	)
	if q != "" {
		if s.src == nil {
			s.notFound(w)
			return
		}
		idx, err := s.names(r)
		if err != nil {
			log.Printf("company search: %v", err)
			http.Error(w, "error", http.StatusInternalServerError)
			return
		}
		matches, more = idx.Search(q, s.root, maxMatches)
	}
	body, err := s.live.CompanySearchPage(q, matches, more)
	if err != nil {
		log.Printf("company search: %v", err)
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(body)
}
