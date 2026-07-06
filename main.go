package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
)

func main() {
	cfg := LoadConfig()
	store := NewEventStore(cfg.RingSize)
	mem := NewRegisterMemory()
	if err := mem.UseStateFile(cfg.StateFile); err != nil {
		log.Fatalf("register state file: %v", err)
	}

	go mustRun("modbus", func() error { return serveModbus(context.Background(), cfg.ModbusAddr, cfg.ModbusUpstream, mem, store) })
	go mustRun("tcp", func() error { return serveRawTCP(cfg.RawTCPAddr, mem, store) })
	go mustRun("udp", func() error { return serveUDP(cfg.UDPAddr, mem, store) })
	go mustRun("mqtt", func() error { return serveMQTT(cfg.MQTTAddr, mem, store) })
	go mustRun("net/rpc", func() error { return serveRPC(cfg.RPCAddr, mem, store) })
	startOptionalGRPC(context.Background(), cfg.GRPCAddr, mem, store)

	mux := http.NewServeMux()
	registerHTTPRoutes(mux, cfg, mem, store)

	log.Printf("web UI/API: http://0.0.0.0%s", cfg.WebAddr)
	log.Printf("modbus TCP: %s; upstream: %q", cfg.ModbusAddr, cfg.ModbusUpstream)
	log.Printf("raw TCP: %s", cfg.RawTCPAddr)
	log.Printf("udp: %s", cfg.UDPAddr)
	log.Printf("mqtt: %s", cfg.MQTTAddr)
	log.Printf("net/rpc: %s", cfg.RPCAddr)
	log.Printf("state file: %q", cfg.StateFile)
	log.Printf("ui default language: %s", cfg.UIDefaultLang)
	if err := http.ListenAndServe(cfg.WebAddr, mux); err != nil {
		log.Fatal(err)
	}
}

func mustRun(name string, fn func() error) {
	if err := fn(); err != nil {
		log.Fatalf("%s: %v", name, err)
	}
}

func registerHTTPRoutes(mux *http.ServeMux, cfg Config, mem *RegisterMemory, store *EventStore) {
	tmpl := template.Must(template.New("index").Parse(indexHTML))
	mux.HandleFunc("/", indexHandler(tmpl, cfg))
	mux.HandleFunc("/events", sseHandler(store))
	mux.HandleFunc("/ws", webSocketHandler(mem, store))
	mux.HandleFunc("/api/events", apiEventsHandler(store))
	mux.HandleFunc("/api/stats", apiStatsHandler(store))
	mux.HandleFunc("/api/config", apiConfigHandler(cfg))
	mux.HandleFunc("/api/health", apiHealthHandler())
	mux.HandleFunc("/api/clear", apiClearHandler(store))
	mux.HandleFunc("/api/registers", apiRegistersHandler(mem, store, "admin"))
	mux.HandleFunc("/api/export/json", apiExportJSONHandler(store))
	mux.HandleFunc("/api/export/csv", apiExportCSVHandler(store))
	mux.HandleFunc("/api/http/send", apiHTTPSendHandler(store))
	mux.HandleFunc("/sink/", sinkHTTPHandler(store))
	mux.HandleFunc("/http/registers", apiRegistersHandler(mem, store, "http"))
	mux.HandleFunc("/rpc", jsonRPCHandler(mem, store))
	mux.HandleFunc("/grpc/", grpcLikeHandler(mem, store))
	mux.HandleFunc("/proxy/", proxyHTTPHandler(store, cfg.HTTPUpstream))
	mux.HandleFunc("/soap", soapXMLHandler(mem, store))
	mux.HandleFunc("/xml", soapXMLHandler(mem, store))
	mux.HandleFunc("/graphql", graphQLHandler(mem, store))
}

func indexHandler(tmpl *template.Template, cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		_ = tmpl.Execute(w, cfg)
	}
}
