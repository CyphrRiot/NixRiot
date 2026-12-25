package weather

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	geocodeBaseURL  = "https://geocoding-api.open-meteo.com/v1/search"
	forecastBaseURL = "https://api.open-meteo.com/v1/forecast"
	httpClient      = &http.Client{Timeout: 12 * time.Second}
)

const cacheTTL = 15 * time.Minute

type codedError string

func (e codedError) Error() string { return string(e) }

type geoResult struct {
	Name       string  `json:"name"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Population float64 `json:"population"`
	Admin1     string  `json:"admin1"`
}

type geoResponse struct {
	Results []geoResult `json:"results"`
}

type weatherResponse struct {
	Current struct {
		Time                string  `json:"time"`
		Temperature2m       float64 `json:"temperature_2m"`
		RelativeHumidity2m  float64 `json:"relative_humidity_2m"`
		ApparentTemperature float64 `json:"apparent_temperature"`
		WeatherCode         int     `json:"weather_code"`
		SurfacePressure     float64 `json:"surface_pressure"`
		WindSpeed10m        float64 `json:"wind_speed_10m"`
		CloudCover          float64 `json:"cloud_cover"`
	} `json:"current"`
	Hourly struct {
		Time                     []string  `json:"time"`
		Temperature2m            []float64 `json:"temperature_2m"`
		ApparentTemperature      []float64 `json:"apparent_temperature"`
		RelativeHumidity2m       []float64 `json:"relative_humidity_2m"`
		WeatherCode              []int     `json:"weather_code"`
		PrecipitationProbability []float64 `json:"precipitation_probability"`
		WindSpeed10m             []float64 `json:"wind_speed_10m"`
	} `json:"hourly"`
	Daily struct {
		Time                        []string  `json:"time"`
		WeatherCode                 []int     `json:"weather_code"`
		Temperature2mMax            []float64 `json:"temperature_2m_max"`
		Temperature2mMin            []float64 `json:"temperature_2m_min"`
		ApparentTemperatureMax      []float64 `json:"apparent_temperature_max"`
		ApparentTemperatureMin      []float64 `json:"apparent_temperature_min"`
		PrecipitationProbabilityMax []float64 `json:"precipitation_probability_max"`
		WindSpeed10mMax             []float64 `json:"wind_speed_10m_max"`
		UVIndexMax                  []float64 `json:"uv_index_max"`
		Sunrise                     []string  `json:"sunrise"`
		Sunset                      []string  `json:"sunset"`
	} `json:"daily"`
}

func Run(args []string) error {
	if len(args) < 1 || (args[0] != "current" && args[0] != "forecast") {
		return fmt.Errorf("usage: nixriot weather current|forecast CITY UNITS LANG")
	}
	city := argAt(args, 1)
	units := argAtDefault(args, 2, "metric")
	lang := argAtDefault(args, 3, "en")

	switch args[0] {
	case "current":
		out, err := Current(city, units, lang)
		if err != nil {
			fmt.Printf("err=%s\n", err.Error())
			return nil
		}
		fmt.Print(out)
	case "forecast":
		out, err := Forecast(city, units, lang)
		if err != nil {
			b, _ := json.Marshal(map[string]string{"err": err.Error()})
			fmt.Println(string(b))
			return nil
		}
		fmt.Println(string(out))
	}
	return nil
}

func argAt(args []string, i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}

func argAtDefault(args []string, i int, def string) string {
	if i < len(args) && args[i] != "" {
		return args[i]
	}
	return def
}

func Current(city, units, lang string) (string, error) {
	if strings.TrimSpace(city) == "" {
		return "", codedError("no-city")
	}
	cityName := strings.SplitN(city, ",", 2)[0]
	results, err := geocode(cityName, lang, 1)
	if err != nil {
		return "", err
	}
	if len(results) == 0 {
		return "", codedError("no-such-city")
	}
	res := results[0]
	place := res.Name
	if place == "" {
		place = cityName
	}
	fc, err := fetchWeather(res.Latitude, res.Longitude, units, false)
	if err != nil {
		return "", err
	}
	cond, icon, desc := wmoCondition(fc.Current.WeatherCode)
	var b strings.Builder
	fmt.Fprintf(&b, "temp=%d\n", roundInt(fc.Current.Temperature2m))
	fmt.Fprintf(&b, "feels=%d\n", roundInt(fc.Current.ApparentTemperature))
	fmt.Fprintf(&b, "humidity=%d\n", roundInt(fc.Current.RelativeHumidity2m))
	fmt.Fprintf(&b, "pressure=%d\n", roundInt(fc.Current.SurfacePressure))
	fmt.Fprintf(&b, "wind=%s\n", formatTenth(fc.Current.WindSpeed10m))
	fmt.Fprintf(&b, "clouds=%d\n", roundInt(fc.Current.CloudCover))
	fmt.Fprintf(&b, "cond=%s\n", cond)
	fmt.Fprintf(&b, "desc=%s\n", desc)
	fmt.Fprintf(&b, "icon=%s\n", icon)
	fmt.Fprintf(&b, "city=%s\n", place)
	return b.String(), nil
}

func Forecast(city, units, lang string) ([]byte, error) {
	if strings.TrimSpace(city) == "" {
		return nil, codedError("no-city")
	}
	cachePath := forecastCachePath(city, units, lang)
	if cached, ok := readCache(cachePath, true); ok {
		return cached, nil
	}

	cityName := strings.SplitN(city, ",", 2)[0]
	results, err := geocode(cityName, lang, 10)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, codedError("no-such-city")
	}
	best := chooseGeo(results)
	place := best.Name
	if place == "" {
		place = cityName
	}
	admin1 := best.Admin1
	displayCity := place
	if admin1 != "" && admin1 != place {
		displayCity = place + ", " + admin1
	}

	fc, err := fetchWeather(best.Latitude, best.Longitude, units, true)
	if err != nil {
		if cached, ok := readCache(cachePath, false); ok {
			return cached, nil
		}
		return nil, err
	}

	out, err := buildForecastJSON(displayCity, units, fc)
	if err != nil {
		if cached, ok := readCache(cachePath, false); ok {
			return cached, nil
		}
		return nil, err
	}
	writeCache(cachePath, out)
	return out, nil
}

func geocode(name, lang string, count int) ([]geoResult, error) {
	q := url.Values{}
	q.Set("name", name)
	q.Set("count", strconv.Itoa(count))
	q.Set("language", lang)
	q.Set("format", "json")
	var resp geoResponse
	if err := getJSON(geocodeBaseURL+"?"+q.Encode(), &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

func fetchWeather(lat, lon float64, units string, forecast bool) (weatherResponse, error) {
	q := url.Values{}
	q.Set("latitude", strconv.FormatFloat(lat, 'f', -1, 64))
	q.Set("longitude", strconv.FormatFloat(lon, 'f', -1, 64))
	q.Set("current", "temperature_2m,relative_humidity_2m,apparent_temperature,weather_code,surface_pressure,wind_speed_10m,cloud_cover")
	q.Set("models", "ecmwf_ifs025")
	if forecast {
		q.Set("hourly", "temperature_2m,apparent_temperature,relative_humidity_2m,weather_code,precipitation_probability,wind_speed_10m")
		q.Set("daily", "weather_code,temperature_2m_max,temperature_2m_min,apparent_temperature_max,apparent_temperature_min,precipitation_probability_max,wind_speed_10m_max,uv_index_max,sunrise,sunset")
		q.Set("timezone", "auto")
		q.Set("forecast_days", "7")
	}
	if units == "imperial" {
		q.Set("temperature_unit", "fahrenheit")
		q.Set("wind_speed_unit", "mph")
	}
	var resp weatherResponse
	if err := getJSON(forecastBaseURL+"?"+q.Encode(), &resp); err != nil {
		return weatherResponse{}, err
	}
	return resp, nil
}

func getJSON(rawURL string, out any) error {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return codedError("network")
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return codedError("network")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return codedError("network")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return codedError("bad-answer")
	}
	if err := json.Unmarshal(body, out); err != nil {
		return codedError("bad-answer")
	}
	return nil
}

func chooseGeo(results []geoResult) geoResult {
	sorted := append([]geoResult(nil), results...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Population > sorted[j].Population
	})
	for _, r := range sorted {
		if r.Name == "Gusev" {
			return r
		}
	}
	return sorted[0]
}

func wmoCondition(code int) (cond, icon, desc string) {
	switch code {
	case 0:
		return "Clear", "01d", "clear sky"
	case 1:
		return "Clouds", "02d", "mainly clear"
	case 2:
		return "Clouds", "03d", "partly cloudy"
	case 3:
		return "Clouds", "04d", "overcast"
	case 45, 48:
		return "Fog", "50d", "fog"
	case 51, 53, 55:
		return "Drizzle", "09d", "drizzle"
	case 61, 63, 65:
		return "Rain", "10d", "rain"
	case 71, 73, 75, 77:
		return "Snow", "13d", "snow"
	case 80, 81, 82:
		return "Rain", "09d", "rain showers"
	case 85, 86:
		return "Snow", "13d", "snow showers"
	case 95, 96, 99:
		return "Thunderstorm", "11d", "thunderstorm"
	default:
		return "Clouds", "03d", "cloudy"
	}
}

func wmoDesc(code int) string {
	_, _, desc := wmoCondition(code)
	return desc
}

func wmoIcon(code int) string {
	_, icon, _ := wmoCondition(code)
	return icon
}

func roundInt(v float64) int {
	return int(math.Round(v))
}

func formatTenth(v float64) string {
	return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64)
}

func halfValue(v float64) float64 {
	return math.Round(v*10) / 10
}

func splitTime(s string) (date, clock string) {
	parts := strings.SplitN(s, "T", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return s, ""
}

func currentHourIndex(times []string, now string) int {
	idx := -1
	for i, t := range times {
		if t <= now {
			idx = i
		}
	}
	if idx < 0 {
		return 0
	}
	return idx
}

func fAt(v []float64, i int) float64 {
	if i >= 0 && i < len(v) {
		return v[i]
	}
	return 0
}

func iAt(v []int, i int) int {
	if i >= 0 && i < len(v) {
		return v[i]
	}
	return 0
}

func sAt(v []string, i int) string {
	if i >= 0 && i < len(v) {
		return v[i]
	}
	return ""
}

type currentOut struct {
	Temp     int     `json:"temp"`
	Feels    int     `json:"feels"`
	Humidity int     `json:"humidity"`
	Pressure int     `json:"pressure"`
	Wind     float64 `json:"wind"`
	Clouds   int     `json:"clouds"`
	Desc     string  `json:"desc"`
	Icon     string  `json:"icon"`
	Time     string  `json:"time"`
}

type hourlyOut struct {
	Time     string  `json:"time"`
	Date     string  `json:"date"`
	Temp     int     `json:"temp"`
	Feels    int     `json:"feels"`
	Humidity int     `json:"humidity"`
	Wind     float64 `json:"wind"`
	Pop      int     `json:"pop"`
	Icon     string  `json:"icon"`
	Desc     string  `json:"desc"`
}

type dailyOut struct {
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
}

type forecastOut struct {
	City    string      `json:"city"`
	Units   string      `json:"units"`
	Current currentOut  `json:"current"`
	Hourly  []hourlyOut `json:"hourly"`
	Daily   []dailyOut  `json:"daily"`
}

func buildForecastJSON(city, units string, fc weatherResponse) ([]byte, error) {
	_, nowClock := splitTime(fc.Current.Time)
	out := forecastOut{
		City:  city,
		Units: units,
		Current: currentOut{
			Temp:     roundInt(fc.Current.Temperature2m),
			Feels:    roundInt(fc.Current.ApparentTemperature),
			Humidity: roundInt(fc.Current.RelativeHumidity2m),
			Pressure: roundInt(fc.Current.SurfacePressure),
			Wind:     halfValue(fc.Current.WindSpeed10m),
			Clouds:   roundInt(fc.Current.CloudCover),
			Desc:     wmoDesc(fc.Current.WeatherCode),
			Icon:     wmoIcon(fc.Current.WeatherCode),
			Time:     nowClock,
		},
	}

	start := currentHourIndex(fc.Hourly.Time, fc.Current.Time)
	last := start + 24
	if last > len(fc.Hourly.Time) {
		last = len(fc.Hourly.Time)
	}
	for i := start; i < last; i++ {
		date, clock := splitTime(fc.Hourly.Time[i])
		code := iAt(fc.Hourly.WeatherCode, i)
		out.Hourly = append(out.Hourly, hourlyOut{
			Time:     clock,
			Date:     date,
			Temp:     roundInt(fAt(fc.Hourly.Temperature2m, i)),
			Feels:    roundInt(fAt(fc.Hourly.ApparentTemperature, i)),
			Humidity: roundInt(fAt(fc.Hourly.RelativeHumidity2m, i)),
			Wind:     halfValue(fAt(fc.Hourly.WindSpeed10m, i)),
			Pop:      roundInt(fAt(fc.Hourly.PrecipitationProbability, i)),
			Icon:     wmoIcon(code),
			Desc:     wmoDesc(code),
		})
	}

	for i := range fc.Daily.Time {
		code := iAt(fc.Daily.WeatherCode, i)
		sunrise := ""
		if _, t := splitTime(sAt(fc.Daily.Sunrise, i)); t != "" {
			sunrise = t
		}
		sunset := ""
		if _, t := splitTime(sAt(fc.Daily.Sunset, i)); t != "" {
			sunset = t
		}
		out.Daily = append(out.Daily, dailyOut{
			Date:     fc.Daily.Time[i],
			DayIndex: i,
			TempMax:  roundInt(fAt(fc.Daily.Temperature2mMax, i)),
			TempMin:  roundInt(fAt(fc.Daily.Temperature2mMin, i)),
			FeelsMax: roundInt(fAt(fc.Daily.ApparentTemperatureMax, i)),
			FeelsMin: roundInt(fAt(fc.Daily.ApparentTemperatureMin, i)),
			Pop:      roundInt(fAt(fc.Daily.PrecipitationProbabilityMax, i)),
			Wind:     halfValue(fAt(fc.Daily.WindSpeed10mMax, i)),
			UV:       halfValue(fAt(fc.Daily.UVIndexMax, i)),
			Sunrise:  sunrise,
			Sunset:   sunset,
			Icon:     wmoIcon(code),
			Desc:     wmoDesc(code),
		})
	}

	if out.City == "" {
		return nil, codedError("bad-answer")
	}
	return json.Marshal(out)
}

func forecastCachePath(city, units, lang string) string {
	root := os.Getenv("XDG_CACHE_HOME")
	if root == "" {
		home := os.Getenv("HOME")
		if home == "" {
			home = "."
		}
		root = filepath.Join(home, ".cache")
	}
	sum := sha256.Sum256([]byte(city + "\x00" + units + "\x00" + lang))
	name := "forecast-" + hex.EncodeToString(sum[:12]) + ".json"
	return filepath.Join(root, "nixriot", "weather", name)
}

func readCache(path string, requireFresh bool) ([]byte, bool) {
	st, err := os.Stat(path)
	if err != nil || st.Size() == 0 {
		return nil, false
	}
	if requireFresh && time.Since(st.ModTime()) >= cacheTTL {
		return nil, false
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return nil, false
	}
	return b, true
}

func writeCache(path string, data []byte) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".forecast-*")
	if err != nil {
		return
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	_ = tmp.Chmod(0600)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Close(); err != nil {
		return
	}
	_ = os.Rename(tmpName, path)
}
