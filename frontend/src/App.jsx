import { useEffect, useMemo, useState } from "react";
import {
  CartesianGrid,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,     
  YAxis,
} from "recharts";

const colors = ["#2563eb", "#ef4444", "#16a34a", "#d97706", "#9333ea", "#0891b2", "#db2777", "#65a30d", "#ea580c", "#4f46e5"];

function toTimestamp(row) {
	const roundToHalfHour = (timestamp) =>
		Math.round(timestamp / (30 * 60 * 1000)) * (30 * 60 * 1000);

	if (row.datetime) {
		const timestamp = new Date(row.datetime).getTime();
		if (!Number.isNaN(timestamp)) return roundToHalfHour(timestamp);
	}
  if (!row.date || !row.time) return Number.NaN;
  const time = row.time.endsWith("+00") ? `${row.time}:00` : row.time;
	const timestamp = new Date(`${row.date}T${time}`).getTime();
	return Number.isNaN(timestamp) ? timestamp : roundToHalfHour(timestamp);
}

function formatTime(timestamp) {
  return new Intl.DateTimeFormat("en-IN", {
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
    timeZone: "Asia/Kolkata",
  }).format(new Date(timestamp));
}

function formatTooltipTime(timestamp) {
	return new Intl.DateTimeFormat("en-IN", {
		month: "short",
		day: "2-digit",
		hour: "2-digit",
		minute: "2-digit",
		hour12: false,
		timeZone: "Asia/Kolkata",
	}).format(new Date(timestamp));
}

function App() {
  const [weatherData, setWeatherData] = useState([]);
  const [activeCity, setActiveCity] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const apiPort = import.meta.env.APP_PORT || "3000";
    const apiURL = `http://${window.location.hostname}:${apiPort}/weatherdata/recent?hours=24`;

    fetch(apiURL)
      .then((response) => {
        if (!response.ok) throw new Error(`Request failed: ${response.status}`);
        return response.json();
      })
      .then((data) => {
        if (!Array.isArray(data)) throw new Error("API returned an invalid response");
        setWeatherData(data);
        setActiveCity(data[0]?.location_name ?? "");
      })
      .catch((requestError) => setError(requestError.message))
      .finally(() => setLoading(false));
  }, []);

  const { cities, chartData } = useMemo(() => {
    const cityNames = [...new Set(weatherData.map((row) => row.location_name))];
    const points = new Map();

    weatherData.forEach((row) => {
      const timestamp = toTimestamp(row);
      if (Number.isNaN(timestamp)) return;
      if (!points.has(timestamp)) points.set(timestamp, { timestamp });
      points.get(timestamp)[row.location_name] = row.temp;
    });

    return {
      cities: cityNames,
      chartData: [...points.values()].sort((a, b) => a.timestamp - b.timestamp),
    };
  }, [weatherData]);

  return (
    <main className="page-shell">
      <section className="weather-card">
        <div className="page-heading">
          <div>
            <p className="eyebrow">India · Last 24 hours</p>
            <h1>Temperature across cities</h1>
          </div>
          {weatherData.length > 0 && <span className="data-count">{weatherData.length} readings</span>}
        </div>

        {error && <p className="error-message">Unable to load weather data: {error}</p>}
        {loading && <p className="loading">Loading weather data...</p>}
        {!loading && !error && weatherData.length === 0 && (
          <p className="loading">The API returned no weather readings for the last 24 hours.</p>
        )}

        {chartData.length > 0 && (
          <>
            <div className="chart-wrap">
              <ResponsiveContainer width="100%" height={440}>
                <LineChart data={chartData} margin={{ top: 16, right: 24, left: 4, bottom: 8 }}>
                  <CartesianGrid stroke="#e5e7eb" strokeDasharray="3 3" vertical={false} />
                  <XAxis dataKey="timestamp" tickFormatter={formatTime} tick={{ fill: "#64748b", fontSize: 12 }} tickLine={false} axisLine={false} />
                  <YAxis unit="°C" tick={{ fill: "#64748b", fontSize: 12 }} tickLine={false} axisLine={false} width={48} />
                  <Tooltip
                    labelFormatter={(timestamp) => formatTooltipTime(timestamp)}
                    formatter={(value, name) => [`${value}°C (${name})`, "Temperature"]}
                    itemSorter={(item) => -Number(item.value)}
                  />
                  {cities.map((city, index) => (
                    <Line
                      key={city}
                      type="monotone"
                      dataKey={city}
                      name={city}
                      stroke={colors[index % colors.length]}
                      strokeWidth={city === activeCity ? 3 : 1.5}
                      strokeOpacity={city === activeCity ? 1 : 0.2}
                      dot={false}
                      activeDot={{ r: 5, strokeWidth: 2, fill: "#fff" }}
                      connectNulls
                    />
                  ))}
                </LineChart>
              </ResponsiveContainer>
            </div>

            <div className="city-legend" aria-label="Select a city">
              {cities.map((city, index) => (
                <button
                  key={city}
                  type="button"
                  className={`city-option ${city === activeCity ? "selected" : ""}`}
                  onClick={() => setActiveCity(city)}
                  aria-pressed={city === activeCity}
                >
                  <span className="legend-dot" style={{ backgroundColor: colors[index % colors.length] }} />
                  {city}
                </button>
              ))}
            </div>
          </>
        )}

        {!loading && !error && weatherData.length > 0 && chartData.length === 0 && (
          <p className="error-message">The API returned readings, but their date/time values could not be plotted.</p>
        )}
      </section>

      <style>{`
        :root { font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; color: #0f172a; background: #f8fafc; }
        * { box-sizing: border-box; }
        body { margin: 0; }
        .page-shell { min-height: 100vh; padding: 48px 24px; background: linear-gradient(145deg, #f8fafc, #eef2ff); }
        .weather-card { max-width: 1180px; margin: 0 auto; padding: 32px; background: rgba(255,255,255,.92); border: 1px solid #e2e8f0; border-radius: 24px; box-shadow: 0 20px 60px rgba(15,23,42,.08); }
        .page-heading { display: flex; justify-content: space-between; align-items: end; gap: 16px; margin-bottom: 24px; }
        .eyebrow { margin: 0 0 8px; color: #6366f1; font-size: 12px; font-weight: 700; letter-spacing: .12em; text-transform: uppercase; }
        h1 { margin: 0; font-size: clamp(26px, 4vw, 40px); letter-spacing: -.04em; }
        .data-count { color: #64748b; font-size: 14px; }
        .chart-wrap { width: 100%; height: 440px; }
        .city-legend { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 16px; }
        .city-option { display: inline-flex; align-items: center; gap: 8px; padding: 8px 12px; color: #64748b; background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 999px; cursor: pointer; font: inherit; font-size: 13px; transition: .2s ease; }
        .city-option:hover, .city-option.selected { color: #0f172a; background: #fff; border-color: #94a3b8; box-shadow: 0 3px 10px rgba(15,23,42,.08); }
        .legend-dot { width: 9px; height: 9px; border-radius: 50%; }
        .error-message { padding: 14px 16px; color: #b91c1c; background: #fef2f2; border-radius: 12px; }
        .loading { color: #64748b; }
        @media (max-width: 640px) { .page-shell { padding: 20px 12px; } .weather-card { padding: 20px 14px; border-radius: 18px; } .page-heading { align-items: start; flex-direction: column; } .chart-wrap { height: 360px; } }
      `}</style>
    </main>
  );
}

export default App;
