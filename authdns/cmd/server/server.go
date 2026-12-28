package main

import (
	"log"
	"os"

	"github.com/dominik-matic/dddns/authdns/internal/db"
	"github.com/dominik-matic/dddns/authdns/internal/dnsserver"
	"github.com/miekg/dns"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbHost := os.Getenv("DB_HOST")
	dbName := os.Getenv("DB_NAME")
	err := db.Connect(dbUser + ":" + dbPass + "@tcp(" + dbHost + ":3306)/" + dbName)
	if err != nil {
		log.Fatalf("DB error: %v", err)
	}

	dns.HandleFunc("dominikmatic.com", dnsserver.HandleDNSRequest)

	errs := make(chan error, 2)
	for _, network := range []string{"udp", "tcp"} {
		server := &dns.Server{Addr: ":1053", Net: network}
		go func() { errs <- server.ListenAndServe() }()
	}

	log.Println("Starting authdns on :1053 (udp+tcp)")
	log.Fatalf("Failed to start authdns: %v", <-errs)
}
