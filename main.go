package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/dhinakaran007/geo-encode/service"
	"github.com/joho/godotenv"
)

func main() {

	godotenv.Load()

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run .\"<address>\"")
		os.Exit(1)
	}

	address := strings.Join(os.Args[1:], " ")

	geolithClient := service.NewGeolith(os.Getenv("GEOLITH_API_KEY"))
	lat, lon, label, err := geolithClient.GeoCode(context.Background(), address)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Matched: %s\nLat: %f, Lon: %f\n", label, lat, lon)
}
