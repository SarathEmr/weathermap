CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS weather_data(
	id UUID PRIMARY KEY,
	location_name TEXT,
	location_id INTEGER,
	country TEXT,
	date DATE,
	time TIME WITH TIME ZONE,
	datetime TIMESTAMP WITH TIME ZONE,

	temp NUMERIC(4,1),
	feels_like NUMERIC(4,1),
	humidity SMALLINT CHECK (humidity >= 0 AND humidity <= 100),
	clouds SMALLINT CHECK (humidity >= 0 AND humidity <= 100)
);
