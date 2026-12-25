package weather

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func withServers(t *testing.T, geoBody string, fcBody string, fcStatus int) (*int, *[]string) {
	t.Helper()
	fcHits := 0
	var queries []string
	geo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(geoBody))
	}))
	fc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fcHits++
		queries = append(queries, r.URL.RawQuery)
		if fcStatus != 0 {
			w.WriteHeader(fcStatus)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fcBody))
	}))
	oldGeo, oldFc := geocodeBaseURL, forecastBaseURL
	geocodeBaseURL = geo.URL
	forecastBaseURL = fc.URL
	t.Cleanup(func() {
		geocodeBaseURL, forecastBaseURL = oldGeo, oldFc
		geo.Close()
		fc.Close()
	})
	return &fcHits, &queries
}

func TestWmoCondition(t *testing.T) {
	cases := []struct {
		code int
		cond string
		icon string
		desc string
	}{
		{0, "Clear", "01d", "clear sky"},
		{1, "Clouds", "02d", "mainly clear"},
		{2, "Clouds", "03d", "partly cloudy"},
		{3, "Clouds", "04d", "overcast"},
		{45, "Fog", "50d", "fog"},
		{48, "Fog", "50d", "fog"},
		{51, "Drizzle", "09d", "drizzle"},
		{61, "Rain", "10d", "rain"},
		{71, "Snow", "13d", "snow"},
		{80, "Rain", "09d", "rain showers"},
		{85, "Snow", "13d", "snow showers"},
		{95, "Thunderstorm", "11d", "thunderstorm"},
		{999, "Clouds", "03d", "cloudy"},
	}
	for _, c := range cases {
		cond, icon, desc := wmoCondition(c.code)
		if cond != c.cond || icon != c.icon || desc != c.desc {
			t.Fatalf("code %d = %q %q %q, want %q %q %q",
				c.code, cond, icon, desc, c.cond, c.icon, c.desc)
		}
	}
}

func TestChooseGeo(t *testing.T) {
	got := chooseGeo([]geoResult{
		{Name: "Springfield", Population: 500000},
		{Name: "Gusev", Population: 1000},
		{Name: "Gusev", Population: 3000},
	})
	if got.Name != "Gusev" || got.Population != 3000 {
		t.Fatalf("chooseGeo = %+v", got)
	}
	got = chooseGeo([]geoResult{
		{Name: "Small", Population: 100},
		{Name: "Large", Population: 9000},
		{Name: "Medium", Population: 500},
	})
	if got.Name != "Large" {
		t.Fatalf("chooseGeo = %+v", got)
	}
}

func TestCurrentOutput(t *testing.T) {
	fcBody := `{"current":{"temperature_2m":45.41,"relative_humidity_2m":24,"apparent_temperature":39.2,"weather_code":3,"surface_pressure":953.4,"wind_speed_10m":0.94,"cloud_cover":84.6}}`
	hits, queries := withServers(t,
		`{"results":[{"name":"Las Vegas","latitude":36.1968,"longitude":-115.2644}]}`,
		fcBody, 0)

	got, err := Current("89128", "imperial", "en")
	if err != nil {
		t.Fatal(err)
	}
	want := "temp=45\nfeels=39\nhumidity=24\npressure=953\nwind=0.9\nclouds=85\ncond=Clouds\ndesc=overcast\nicon=04d\ncity=Las Vegas\n"
	if got != want {
		t.Fatalf("Current output:\n%s\nwant:\n%s", got, want)
	}
	if *hits != 1 {
		t.Fatalf("forecast hits = %d, want 1", *hits)
	}
	q := (*queries)[0]
	for _, part := range []string{"models=ecmwf_ifs025", "temperature_unit=fahrenheit", "wind_speed_unit=mph"} {
		if !strings.Contains(q, part) {
			t.Fatalf("forecast query missing %q: %s", part, q)
		}
	}
}

func TestCurrentErrors(t *testing.T) {
	if _, err := Current("", "metric", "en"); err == nil || err.Error() != "no-city" {
		t.Fatalf("empty city err = %v", err)
	}
	withServers(t, `{"results":[]}`, `{}`, 0)
	if _, err := Current("Nowhere", "metric", "en"); err == nil || err.Error() != "no-such-city" {
		t.Fatalf("no results err = %v", err)
	}
	withServers(t, `{"results":[{"name":"X","latitude":1,"longitude":2}]}`, `not json`, 0)
	if _, err := Current("X", "metric", "en"); err == nil || err.Error() != "bad-answer" {
		t.Fatalf("bad json err = %v", err)
	}
	withServers(t, `{"results":[{"name":"X","latitude":1,"longitude":2}]}`, `{}`, 500)
	if _, err := Current("X", "metric", "en"); err == nil || err.Error() != "bad-answer" {
		t.Fatalf("http 500 err = %v", err)
	}
}

func TestRunUsage(t *testing.T) {
	if err := Run(nil); err == nil {
		t.Fatal("Run(nil) should return usage error")
	}
	if err := Run([]string{"bogus"}); err == nil {
		t.Fatal("Run(bogus) should return usage error")
	}
}

func forecastFixture() string {
	hours := make([]string, 0, 48)
	temps := make([]float64, 0, 48)
	feels := make([]float64, 0, 48)
	humidity := make([]float64, 0, 48)
	codes := make([]int, 0, 48)
	pop := make([]float64, 0, 48)
	wind := make([]float64, 0, 48)
	base := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 48; i++ {
		hours = append(hours, base.Add(time.Duration(i)*time.Hour).Format("2006-01-02T15:04"))
		temps = append(temps, 40+float64(i))
		feels = append(feels, 39+float64(i))
		humidity = append(humidity, 50+float64(i))
		codes = append(codes, []int{0, 2, 3}[i%3])
		pop = append(pop, float64(i%5))
		wind = append(wind, 2.25+float64(i)/10)
	}
	fixture := map[string]any{
		"current": map[string]any{
			"time": "2026-12-25T10:30", "temperature_2m": 45.4,
			"relative_humidity_2m": 55.2, "apparent_temperature": 40.1,
			"weather_code": 3, "surface_pressure": 1000.4,
			"wind_speed_10m": 4.46, "cloud_cover": 80.2,
		},
		"hourly": map[string]any{
			"time": hours, "temperature_2m": temps,
			"apparent_temperature": feels, "relative_humidity_2m": humidity,
			"weather_code": codes, "precipitation_probability": pop,
			"wind_speed_10m": wind,
		},
		"daily": map[string]any{
			"time":                          []string{"2026-12-25", "2026-12-26"},
			"weather_code":                  []int{3, 61},
			"temperature_2m_max":            []float64{50.2, 47.8},
			"temperature_2m_min":            []float64{30.4, 28.1},
			"apparent_temperature_max":      []float64{48.6, 45.2},
			"apparent_temperature_min":      []float64{28.8, 26.5},
			"precipitation_probability_max": []float64{20, 90},
			"wind_speed_10m_max":            []float64{10.25, 12.5},
			"uv_index_max":                  []float64{2.54, 1.2},
			"sunrise":                       []string{"2026-12-25T07:30", "2026-12-26T07:31"},
			"sunset":                        []string{"2026-12-25T17:15", "2026-12-26T17:16"},
		},
	}
	b, _ := json.Marshal(fixture)
	return string(b)
}

func TestForecastJSONAndCache(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	fcBody := forecastFixture()
	hits, _ := withServers(t,
		`{"results":[{"name":"Springfield","population":100},{"name":"Portland","latitude":45.5,"longitude":-122.6,"admin1":"Oregon","population":5000}]}`,
		fcBody, 0)

	out, err := Forecast("97201", "imperial", "en")
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		City    string `json:"city"`
		Units   string `json:"units"`
		Current struct {
			Temp     int     `json:"temp"`
			Feels    int     `json:"feels"`
			Humidity int     `json:"humidity"`
			Pressure int     `json:"pressure"`
			Wind     float64 `json:"wind"`
			Clouds   int     `json:"clouds"`
			Desc     string  `json:"desc"`
			Icon     string  `json:"icon"`
			Time     string  `json:"time"`
		} `json:"current"`
		Hourly []struct {
			Time     string  `json:"time"`
			Date     string  `json:"date"`
			Temp     int     `json:"temp"`
			Feels    int     `json:"feels"`
			Humidity int     `json:"humidity"`
			Wind     float64 `json:"wind"`
			Pop      int     `json:"pop"`
			Icon     string  `json:"icon"`
			Desc     string  `json:"desc"`
		} `json:"hourly"`
		Daily []struct {
			Date     string  `json:"date"`
			DayIndex int     `json:"dayIndex"`
			TempMax  int     `json:"tempMax"`
			TempMin  int     `json:"tempMin"`
			FeelsMax int     `json:"feelsMax"`
			FeelsMin int     `json:"feelsMin"`
			Pop      int     `json:"pop"`
			Wind     float64 `json:"wind"`
			UV       float64 `json:"uv"`
			Sunrise  string  `json:"sunrise"`
			Sunset   string  `json:"sunset"`
			Icon     string  `json:"icon"`
			Desc     string  `json:"desc"`
		} `json:"daily"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid output JSON: %v\n%s", err, out)
	}
	if got.City != "Portland, Oregon" || got.Units != "imperial" {
		t.Fatalf("city/units = %q/%q", got.City, got.Units)
	}
	if got.Current.Temp != 45 || got.Current.Feels != 40 || got.Current.Humidity != 55 ||
		got.Current.Pressure != 1000 || got.Current.Wind != 4.5 || got.Current.Clouds != 80 ||
		got.Current.Desc != "overcast" || got.Current.Icon != "04d" || got.Current.Time != "10:30" {
		t.Fatalf("current = %+v", got.Current)
	}
	if len(got.Hourly) != 24 {
		t.Fatalf("hourly len = %d, want 24", len(got.Hourly))
	}
	h0 := got.Hourly[0]
	if h0.Time != "10:00" || h0.Date != "2026-12-25" || h0.Temp != 50 ||
		h0.Feels != 49 || h0.Humidity != 60 || h0.Pop != 0 || h0.Icon != "03d" ||
		h0.Desc != "partly cloudy" {
		t.Fatalf("hourly[0] = %+v", h0)
	}
	if len(got.Daily) != 2 {
		t.Fatalf("daily len = %d, want 2", len(got.Daily))
	}
	d0 := got.Daily[0]
	if d0.Date != "2026-12-25" || d0.DayIndex != 0 || d0.TempMax != 50 ||
		d0.TempMin != 30 || d0.FeelsMax != 49 || d0.FeelsMin != 29 ||
		d0.Pop != 20 || d0.Wind != 10.3 || d0.UV != 2.5 || d0.Sunrise != "07:30" ||
		d0.Sunset != "17:15" || d0.Icon != "04d" || d0.Desc != "overcast" {
		t.Fatalf("daily[0] = %+v", d0)
	}
	if *hits != 1 {
		t.Fatalf("hits = %d, want 1", *hits)
	}

	out2, err := Forecast("97201", "imperial", "en")
	if err != nil {
		t.Fatal(err)
	}
	if string(out2) != string(out) {
		t.Fatal("cached output differs")
	}
	if *hits != 1 {
		t.Fatalf("cache miss, hits = %d", *hits)
	}

	cachePath := forecastCachePath("97201", "imperial", "en")
	st, err := os.Stat(cachePath)
	if err != nil {
		t.Fatalf("cache file missing: %v", err)
	}
	if st.Mode().Perm() != 0600 {
		t.Fatalf("cache mode = %o, want 600", st.Mode().Perm())
	}
	if !strings.Contains(cachePath, filepath.Join("nixriot", "weather")) {
		t.Fatalf("cache path = %s", cachePath)
	}
}

func TestForecastCacheExpiry(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	fcBody := forecastFixture()
	hits, _ := withServers(t,
		`{"results":[{"name":"Portland","latitude":45.5,"longitude":-122.6,"admin1":"Oregon"}]}`,
		fcBody, 0)
	if _, err := Forecast("97201", "metric", "en"); err != nil {
		t.Fatal(err)
	}
	if *hits != 1 {
		t.Fatalf("hits = %d, want 1", *hits)
	}
	cachePath := forecastCachePath("97201", "metric", "en")
	old := time.Now().Add(-cacheTTL - time.Minute)
	if err := os.Chtimes(cachePath, old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := Forecast("97201", "metric", "en"); err != nil {
		t.Fatal(err)
	}
	if *hits != 2 {
		t.Fatalf("stale cache not refreshed, hits = %d", *hits)
	}
}

func TestForecastErrors(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	if _, err := Forecast("", "metric", "en"); err == nil || err.Error() != "no-city" {
		t.Fatalf("empty city err = %v", err)
	}
	withServers(t, `{"results":[]}`, `{}`, 0)
	if _, err := Forecast("Nowhere", "metric", "en"); err == nil || err.Error() != "no-such-city" {
		t.Fatalf("no results err = %v", err)
	}
	withServers(t, `{"results":[{"name":"Portland","latitude":45,"longitude":-122}]}`, `{}`, 500)
	if _, err := Forecast("Portland", "metric", "en"); err == nil || err.Error() != "bad-answer" {
		t.Fatalf("http 500 err = %v", err)
	}
}

func TestForecastCacheKeyVariesByUnitsAndLang(t *testing.T) {
	a := forecastCachePath("97201", "metric", "en")
	b := forecastCachePath("97201", "imperial", "en")
	c := forecastCachePath("97201", "metric", "tr")
	if a == b || a == c || b == c {
		t.Fatalf("cache paths collide: %s %s %s", a, b, c)
	}
}
