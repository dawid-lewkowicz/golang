package grid

import "grid-simulator/internal/types"

type Predictor interface {
	ForecastChan() <-chan types.ForecastReport // wystawienie kanału z prognozami dla GridHub
}