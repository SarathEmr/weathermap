import { useEffect, useState } from "react";

function App() {
  const [weatherData, setWeatherData] = useState([]);
  const [error, setError] = useState("");

  useEffect(() => {
    const apiURL = `http://${window.location.hostname}:${import.meta.env.APP_PORT}/weatherdata`;
    console.log("Weather API URL:", apiURL);

    fetch(apiURL)
      .then((response) => {
        if (!response.ok) throw new Error(`Request failed: ${response.status}`);
        return response.json();
      })
      .then(setWeatherData)
      .catch((requestError) => setError(requestError.message));
  }, []);

  return (
    <main>
      <h1>Weather data v2</h1>
      {error && <p>{error}</p>}
      {!error && weatherData.length === 0 && <p>Loading...</p>}
      {weatherData.length > 0 && (
        <pre>{JSON.stringify(weatherData, null, 2)}</pre>
      )}
    </main>
  );
}

export default App;
