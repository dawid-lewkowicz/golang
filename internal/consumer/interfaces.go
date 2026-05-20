package consumer

import "grid-simulator/internal/types"

type Consumer interface {
	GetID() string               // zwraca nazwę odbiorcy
	GetPriority() types.Priority // zwraca priorytet
	Start(hubDemandChan chan<- types.DemandReport) // ciągłe wysyłanie żądań o prąd do huba
}