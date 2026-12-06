package api

import (
	"net/http"

	"github.com/fiskus-online/fiskus/backend/internal/calloff"
)

// Záznamy o tovare v režime call-off stock.

func (s *Server) listCallOff(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	out, err := s.App.CallOffList(r.Context(), cid)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) saveCallOff(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	var in calloff.Entry
	if !decode(w, r, &in) {
		return
	}
	in.ID = 0
	if r.PathValue("id") != "" {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		in.ID = id
	}
	out, err := s.App.SaveCallOff(r.Context(), cid, in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) deleteCallOff(w http.ResponseWriter, r *http.Request) {
	s.deleteEntity(w, r, func(cid, id int64) error { return s.App.DeleteCallOff(r.Context(), cid, id) })
}
