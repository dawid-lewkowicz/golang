package energy

import (
	"context"
	"sync"

	"grid-simulator/internal/types"
)

type OZEPlant struct {
	weatherChan <-chan types.WeatherData
	maxPower    float64
	currentMW   float64
	limitMW     float64
	mu          sync.Mutex
}

func NewOZEPlant(weather <-chan types.WeatherData, max float64) *OZEPlant {
	return &OZEPlant{
		weatherChan: weather,
		maxPower:    max,
		limitMW:     max,
	}
}

func (o *OZEPlant) Run(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case w := <-o.weatherChan:
			windFactor := w.WindSpeed / 20.0
			if windFactor > 1.0 {
				windFactor = 1.0
			}

			power := o.maxPower * ((windFactor + w.SunSoC) / 2.0)

			o.mu.Lock()
			if power > o.limitMW {
				o.currentMW = o.limitMW
			} else {
				o.currentMW = power
			}
			o.mu.Unlock()
		}
	}
}

func (o *OZEPlant) Generate() float64 {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.currentMW
}

func (o *OZEPlant) SetCurtailment(limit float64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.limitMW = limit
}

// brak bezwładności jak u węgla więc funkcje sa puste
func (o *OZEPlant) Start() {}
func (o *OZEPlant) Stop()  {}
func (o *OZEPlant) IsOn() bool { return true }