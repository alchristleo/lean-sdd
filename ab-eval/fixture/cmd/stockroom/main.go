// Command stockroom serves the stock API.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"example.com/stockroom"
)

func main() {
	path := flag.String("config", "config/stockroom.json", "path to the JSON config file")
	flag.Parse()
	cfg, err := stockroom.LoadConfig(*path)
	if err != nil {
		log.Fatal(err)
	}
	store := stockroom.NewMemStore()
	if cfg.DefaultWarehouse != "" {
		w := stockroom.Warehouse{Code: cfg.DefaultWarehouse, Name: "Default warehouse", Capacity: cfg.MaxWarehouseUnits}
		if err := store.PutWarehouse(w); err != nil {
			log.Fatal(err)
		}
	}
	log.Printf("listening on %s", cfg.Addr)
	log.Fatal(http.ListenAndServe(cfg.Addr, stockroom.NewHandler(store, os.Stderr)))
}
