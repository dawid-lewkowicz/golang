package weather

import (
	"context"
	"math/rand"
	"sync"
	"time"

	"grid-simulator/internal/types"
)

type Station struct {
	outChan chan<- types.WeatherData
	wind    float64
	sun     float64
}

func NewStation(out chan<- types.WeatherData) *Station {
	return &Station{
		outChan: out,
		wind:    10.0,
		sun:     0.5,
	}
}

func (s *Station) Run(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	
	ticker := time.NewTicker(types.WeatherStep)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.wind += (rand.Float64() * 2) - 1.0 
			if s.wind < 0 { s.wind = 0 }
			if s.wind > 25 { s.wind = 25 }

			s.sun += (rand.Float64() * 0.1) - 0.05
			if s.sun < 0 { s.sun = 0 }
			if s.sun > 1 { s.sun = 1 }

			s.outChan <- types.WeatherData{
				WindSpeed: s.wind,
				SunSoC:    s.sun,
			}
		}
	}
}