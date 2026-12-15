// VisioBin IoT simulator: posts telemetry and classifications to the backend
// so the dashboard can be exercised without Raspberry Pi / ESP32 hardware.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"time"
)

type bin struct {
	ID     string `json:"id"`
	APIKey string `json:"api_key"`
}

type telemetry struct {
	BinID               string  `json:"bin_id"`
	WeightOrganicKg     float64 `json:"weight_organic_kg"`
	WeightInorganicKg   float64 `json:"weight_inorganic_kg"`
	GasAmoniaPpm        float64 `json:"gas_amonia_ppm"`
	DistanceOrganicCm   float64 `json:"distance_organic_cm"`
	DistanceInorganicCm float64 `json:"distance_inorganic_cm"`
	BatteryPct          int     `json:"battery_pct"`
	WifiRssiDbm         int     `json:"wifi_rssi_dbm"`
}

type classification struct {
	BinID           string  `json:"bin_id"`
	PredictedClass  string  `json:"predicted_class"`
	Confidence      float64 `json:"confidence"`
	InferenceTimeMs int     `json:"inference_time_ms"`
}

type client struct {
	base string
	http *http.Client
}

func (c *client) do(method, path, authHeader, authValue string, body any, out any) error {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequest(method, c.base+path, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if authHeader != "" {
		req.Header.Set(authHeader, authValue)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("%s %s: HTTP %d", method, path, res.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func (c *client) bearer(path, token string, body, out any) error {
	return c.do("POST", path, "Authorization", "Bearer "+token, body, out)
}

func (c *client) apiKey(path, key string, body any) error {
	return c.do("POST", path, "X-API-Key", key, body, nil)
}

func main() {
	base := flag.String("url", "http://localhost:8082/api/v1", "API base URL")
	interval := flag.Duration("interval", 5*time.Second, "interval between readings")
	user := flag.String("user", "admin", "login username")
	pass := flag.String("pass", "Admin123", "login password")
	scenario := flag.String("scenario", "default", "default|filling|gas|mixed")
	flag.Parse()

	c := &client{base: *base, http: &http.Client{Timeout: 5 * time.Second}}

	var loginRes struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := c.bearer("/auth/login", "", map[string]string{"username": *user, "password": *pass}, &loginRes); err != nil {
		log.Fatalf("login: %v", err)
	}
	token := loginRes.Data.Token
	if token == "" {
		log.Fatal("login returned empty token")
	}

	var bins struct {
		Data []bin `json:"data"`
	}
	if err := c.do("GET", "/bins", "Authorization", "Bearer "+token, nil, &bins); err != nil {
		log.Fatalf("list bins: %v", err)
	}
	if len(bins.Data) == 0 {
		log.Fatal("no bins registered")
	}
	b := bins.Data[0]
	if b.APIKey == "" {
		log.Fatal("bin has no api_key")
	}
	log.Printf("simulating bin %s scenario=%s interval=%s", b.ID, *scenario, *interval)

	fill := 0.0
	tick := 0
	for {
		tick++
		switch *scenario {
		case "filling":
			fill = math.Min(95, fill+1.5)
		case "gas":
			fill = math.Min(60, fill+0.3)
		case "mixed":
			fill = math.Min(90, fill+0.8)
		default:
			fill = 5 + 3*math.Sin(float64(tick)/6)
		}

		organicKg := fill / 100 * 20 * 0.6
		inorganicKg := fill / 100 * 20 * 0.4
		gas := 8 + rand.Float64()*12
		if *scenario == "gas" {
			gas = 60 + rand.Float64()*40
		}

		t := telemetry{
			BinID:               b.ID,
			WeightOrganicKg:     round(organicKg),
			WeightInorganicKg:   round(inorganicKg),
			GasAmoniaPpm:        round(gas),
			DistanceOrganicCm:   round(50 * (1 - fill/100)),
			DistanceInorganicCm: round(50 * (1 - fill/200)),
			BatteryPct:          max(0, 95-tick/120),
			WifiRssiDbm:         -50 - rand.Intn(15),
		}
		if err := c.apiKey("/telemetry", b.APIKey, t); err != nil {
			log.Printf("telemetry: %v", err)
		} else {
			log.Printf("telemetry fill=%.0f%% gas=%.0fppm", fill, gas)
		}

		if tick%3 == 0 {
			label := "organic"
			if rand.Float64() < 0.4 {
				label = "inorganic"
			}
			cl := classification{
				BinID:           b.ID,
				PredictedClass:  label,
				Confidence:      round(0.86 + rand.Float64()*0.13),
				InferenceTimeMs: 65 + rand.Intn(40),
			}
			if err := c.apiKey("/classifications", b.APIKey, cl); err != nil {
				log.Printf("classification: %v", err)
			} else {
				log.Printf("classification %s %.2f", label, cl.Confidence)
			}
		}

		time.Sleep(*interval)
	}
}

func round(v float64) float64 {
	return math.Round(v*100) / 100
}
