package weather

import "grid-simulator/internal/types"

type WeatherProvider interface {
	Subscribe(ch chan<- types.WeatherData) // rejestracja chętnych na otrzymanie pogody
}