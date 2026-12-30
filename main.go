// A fleet maintenance page with an AI Connect chat that answers from this server's own MCP tools.
package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed web
var web embed.FS

func handler() http.Handler {
	pages, err := fs.Sub(web, "web")
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/mcp", handleMCP)
	// The page draws its table from the same data the tools read, so a visitor can check an answer against it.
	mux.HandleFunc("/api/units", func(w http.ResponseWriter, _ *http.Request) {
		rows := make([]object, 0, len(fleet))
		for _, u := range fleet {
			rows = append(rows, object{"code": u.Code, "type": u.Type, "site": u.Site, "status": u.Status,
				"hourMeter": u.HourMeter, "hoursLeft": u.HoursLeft()})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(rows)
	})
	mux.Handle("/", http.FileServerFS(pages))
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "7108"
	}
	server := &http.Server{Addr: ":" + port, Handler: handler(), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("http://localhost:%s", port)
	log.Fatal(server.ListenAndServe())
}
