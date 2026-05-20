package grid

import (
	"context"
	"sync"

	"grid-simulator/internal/types"
)

type BasicPredictor struct {
	weatherChan  <-chan types.WeatherData
	forecastChan chan<- types.ForecastReport
	buffer []types.WeatherData
}

func NewPredictor(weather <-chan types.WeatherData, forecast chan<- types.ForecastReport) *BasicPredictor {
	return &BasicPredictor{
		weatherChan:  weather,
		forecastChan: forecast,
		buffer:       make([]types.WeatherData, 0, types.WeatherSamplesPerGrid),
	}
}

func (p *BasicPredictor) Run(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case data := <-p.weatherChan:
			p.buffer = append(p.buffer, data)

			if len(p.buffer) >= types.WeatherSamplesPerGrid {
				pierwszy := p.buffer[0].WindSpeed
				ostatni := p.buffer[len(p.buffer)-1].WindSpeed
				zmiana := ostatni - pierwszy

				prognoza := types.ForecastReport{
					TrendDeltaMW: zmiana * 2.0,
					TargetStep:   types.ForecastHorizon,
				}

				p.forecastChan <- prognoza
				
				p.buffer = p.buffer[:0] 
			}
		}
	}
}