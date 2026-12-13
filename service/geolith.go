package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const geolithSearchURL = "https://api.geolith.app/v1/search"

type geoJSONResponse struct {
	Features []struct {
		Geometry struct {
			Coordinates []float64 `json:"coordinates"`
		} `json:"geometry"`
		Properties struct {
			Label string `json:"label"`
		} `json:"properties"`
	} `json:"features"`
}

type geolith struct {
	BaseUrl string
	Apikey  string
}

func NewGeolith(apiKey string) *geolith {
	return &geolith{
		BaseUrl: geolithSearchURL,
		Apikey:  apiKey,
	}
}

func (g *geolith) GeoCode(ctx context.Context, address string) (lat, lon float64, label string, err error) {
	u, err := url.Parse(g.BaseUrl)

	if err != nil {
		return 0, 0, "", err
	}

	q := u.Query()
	q.Set("text", address)
	q.Set("size", "1")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, 0, "", err
	}

	if g.Apikey != "" {
		req.Header.Set("Authorization", "Bearer "+g.Apikey)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)

	if err != nil {
		return 0, 0, "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return 0, 0, "", fmt.Errorf("geolith API returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var result geoJSONResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, 0, "", fmt.Errorf("failed to decode response %w", err)
	}

	if len(result.Features) == 0 || len(result.Features[0].Geometry.Coordinates) < 2 {
		return 0, 0, "", errors.New("no coordinates found for the given address")
	}

	coords := result.Features[0].Geometry.Coordinates
	lon, lat = coords[0], coords[1]
	label = result.Features[0].Properties.Label
	return lat, lon, label, nil
}
