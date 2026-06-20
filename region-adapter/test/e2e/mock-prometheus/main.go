// Mock Prometheus server for Region Adapter end-to-end validation.
//
// It returns a single instant-vector sample for any /api/v1/query request,
// carrying enough labels (cluster, instance, node, namespace,
// label_kubesphere_io_workspace) so that all phase-1 metric groups can be
// transformed into global_* summary metrics.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type promResponse struct {
	Status    string      `json:"status"`
	Data      promData    `json:"data"`
	Error     string      `json:"error,omitempty"`
	ErrorType string      `json:"errorType,omitempty"`
}

type promData struct {
	ResultType string       `json:"resultType"`
	Result     []promSample `json:"result"`
}

type promSample struct {
	Metric map[string]string `json:"metric"`
	Value  [2]interface{}    `json:"value"`
}

func queryHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	if query == "" {
		query = r.FormValue("query")
	}
	log.Printf("mock-prometheus: query=%s", query)

	resp := promResponse{
		Status: "success",
		Data: promData{
			ResultType: "vector",
			Result: []promSample{
				{
					Metric: map[string]string{
						"cluster":                       "cluster-a",
						"instance":                      "node-1",
						"node":                          "node-1",
						"namespace":                     "default",
						"label_kubesphere_io_workspace": "system-workspace",
					},
					Value: [2]interface{}{time.Now().Unix(), "1"},
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func main() {
	http.HandleFunc("/api/v1/query", queryHandler)
	http.HandleFunc("/-/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	addr := os.Getenv("PORT")
	if addr == "" {
		addr = ":9090"
	}
	log.Printf("mock-prometheus listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("mock-prometheus: %v", err)
	}
}
