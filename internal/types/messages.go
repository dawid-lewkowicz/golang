package types

type DemandReport struct { // żądanie odbiorcy do centrali
	ID         string
	PDemand    float64
	Priority   Priority
	ResponseCh chan SupplyStatus // prywatny kanał, przez który Hub odeśle odpowiedź tylko do tego jednego odbiorcy
}

type SupplyStatus struct { // przyznana energia
	AllocatedMW float64
	Reason      string
}

type WeatherData struct {
	WindSpeed float64
	SunSoC    float64 // nasłonecznienie
}

type ForecastReport struct { // prognoza którą Predictow wysyła do huba
	TrendDeltaMW float64 // zmiana mocy z paneli i wiatraków
	TargetStep   int     // na kiedy jest ta prognoza
}