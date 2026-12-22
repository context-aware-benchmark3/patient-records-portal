package main

import (
	"log"
	"os"

	"patient-records-portal/internal/claims"
	"patient-records-portal/internal/export"
	"patient-records-portal/internal/store"
	"patient-records-portal/internal/web"
)

func main() {
	st, err := store.Open(env("DATABASE_PATH", "data/portal.db"))
	if err != nil {
		log.Fatal(err)
	}
	if err := st.Seed(env("DOCUMENT_DIR", "storage/documents")); err != nil {
		log.Fatal(err)
	}

	claimsAddr := env("CLAIMS_SERVICE_ADDR", "127.0.0.1:9091")
	go func() {
		if err := claims.Serve(claimsAddr, st); err != nil {
			log.Fatal(err)
		}
	}()

	queue := export.NewQueue(st, env("EXPORT_DIR", "exports"))
	go queue.Run()

	srv, err := web.NewServer(st, queue, claims.NewClient("http://"+claimsAddr))
	if err != nil {
		log.Fatal(err)
	}
	addr := env("ADDR", ":8080")
	log.Printf("Riverside Patient Portal listening on %s", addr)
	if err := srv.Run(addr); err != nil {
		log.Fatal(err)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
