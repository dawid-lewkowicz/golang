package types

import "time"

const (
	WeatherStep = 5 * time.Millisecond
	GridStep = 100 * time.Millisecond

	WeatherSamplesPerGrid = 12
	ForecastHorizon = 5
)

type Priority int

const (
	PriorityCritical    Priority = 1
	PriorityIndustrial  Priority = 2
	PriorityResidential Priority = 3
)