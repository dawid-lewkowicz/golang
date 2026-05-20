package consumer

import (
	"context"
	"sync"
	"time"

	"grid-simulator/internal/types"
)

type ProfileConsumer struct {
	id          string
	priority    types.Priority
	baseDemand  float64
	profileFunc func(hour int, base float64) float64
}

func NewResidential(id string, base float64) *ProfileConsumer {
	return &ProfileConsumer{
		id: id, priority: types.PriorityResidential, baseDemand: base,
		profileFunc: func(hour int, base float64) float64 {
			// szczyty zapotrzebowania
			if (hour >= 7 && hour <= 9) || (hour >= 18 && hour <= 22) {
				return base * 1.5
			}
			return base * 0.4
		},
	}
}

func NewIndustrial(id string, base float64) *ProfileConsumer {
	return &ProfileConsumer{
		id: id, priority: types.PriorityIndustrial, baseDemand: base,
		profileFunc: func(hour int, base float64) float64 {
			//szczyt zapotrzebowania
			if hour >= 6 && hour <= 18 {
				if hour == 8 || hour == 14 {
					return base * 1.8
				}
				return base
			}
			return base * 0.2
		},
	}
}

func NewCritical(id string, base float64) *ProfileConsumer {
	return &ProfileConsumer{
		id: id, priority: types.PriorityCritical, baseDemand: base,
		profileFunc: func(hour int, base float64) float64 {
			return base
		},
	}
}

func (c *ProfileConsumer) Run(ctx context.Context, wg *sync.WaitGroup, hubChan chan<- types.DemandReport) {
	defer wg.Done()
	ticker := time.NewTicker(types.GridStep)
	defer ticker.Stop()

	myResponseChan := make(chan types.SupplyStatus)
	simHour := 0

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			currentDemand := c.profileFunc(simHour, c.baseDemand)

			req := types.DemandReport{
				ID:         c.id,
				PDemand:    currentDemand,
				Priority:   c.priority,
				ResponseCh: myResponseChan,
			}
			hubChan <- req

			status := <-myResponseChan

			if status.AllocatedMW < currentDemand {
			}

			simHour = (simHour + 1) % 24
		}
	}
}