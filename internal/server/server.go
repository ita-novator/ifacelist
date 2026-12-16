// Package server exposes the interface table as a read-only JSON endpoint.
package server

import (
	"encoding/json"
	"net/http"

	"github.com/ita-novator/ifacelist/internal/iface"
)

// Handler returns a mux serving GET /interfaces. The upOnly flag mirrors the
// command line filter so both views stay consistent.
func Handler(upOnly bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/interfaces", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		list, err := iface.List(upOnly)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(list); err != nil {
			http.Error(w, "encode failed", http.StatusInternalServerError)
		}
	})
	return mux
}
