# WeatherAPI.com API Query Information

This document provides the information needed to create a Postman query (or similar API testing tool) to fetch the raw API response from WeatherAPI.com.

## API Endpoint

**URL:** `https://api.weatherapi.com/v1/forecast.json`

**Method:** `GET`

## Query Parameters

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `key` | string | Yes | Your WeatherAPI.com API key | `your-api-key-here` |
| `q` | string | Yes | Location query (latitude,longitude format) | `29.1872,-82.1401` |
| `days` | number | No | Number of forecast days (default: 5) | `5` |
| `aqi` | string | No | Include air quality data (default: 'no') | `no` |
| `alerts` | string | No | Include weather alerts (default: 'no') | `no` |

## Example Query

### Using Postman

1. **Method:** GET
2. **URL:** `https://api.weatherapi.com/v1/forecast.json`
3. **Params tab:**
   - `key`: `your-api-key-here`
   - `q`: `29.1872,-82.1401`
   - `days`: `5`
   - `aqi`: `no`
   - `alerts`: `no`

### Using cURL

```bash
curl "https://api.weatherapi.com/v1/forecast.json?key=YOUR_API_KEY&q=29.1872,-82.1401&days=5&aqi=no&alerts=no"
```

## Getting Configuration Values

### API Key
The API key is stored in your application config at:
- **Config file:** `data/config.json`
- **Path:** `modules.weather.apiKey`

### Location Coordinates
The location coordinates are stored in your application config at:
- **Config file:** `data/config.json`
- **Path:** `modules.weather.location.latitude` and `modules.weather.location.longitude`
- **Format:** Combine as `latitude,longitude` (e.g., `29.1872,-82.1401`)

### Forecast Days
The number of forecast days is stored in your application config at:
- **Config file:** `data/config.json`
- **Path:** `modules.weather.forecastDays`
- **Default:** `5`

## Response Structure

The API response includes:
- `current`: Current weather conditions
- `forecast.forecastday[]`: Array of forecast days
  - Index 0: Today
  - Index 1+: Future days (tomorrow, day after, etc.)
- `location`: Location information

## Notes

- The `forecastday` array includes today as the first element (index 0)
- When requesting 3 days (free plan limit), you'll receive 4 items total (today + 3 future days)
- The application code skips index 0 (today) when displaying the 3-day forecast, since today is shown separately in the "Currently" section

