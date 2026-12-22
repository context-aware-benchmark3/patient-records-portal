package claims

import (
	"encoding/json"
	"net/http"
	"strconv"

	"patient-records-portal/internal/store"
)

func Serve(addr string, st *store.Store) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /claims/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "Invalid claim reference"})
			return
		}
		claim, err := st.GetClaim(id)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "Claim not found"})
			return
		}
		_ = json.NewEncoder(w).Encode(claim)
	})
	return http.ListenAndServe(addr, mux)
}
