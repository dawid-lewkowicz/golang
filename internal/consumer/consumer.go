package consumer

import (
	"context"
	"sync"
	"time"

	"grid-simulator/internal/types"
)

type BaseConsumer struct {
	id       string
	priority types.Priority
	pDemand  float64
}

func NewConsumer(id string, prio types.Priority, demand float64) *BaseConsumer {
	return &BaseConsumer{
		id:       id,
		priority: prio,
		pDemand:  demand,
	}
}

func (c *BaseConsumer) Run(ctx context.Context, wg *sync.WaitGroup, hubChan chan<- types.DemandReport) {
	defer wg.Done()

	ticker := time.NewTicker(types.GridStep)
	defer ticker.Stop()

	myResponseChan := make(chan types.SupplyStatus)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			req := types.DemandReport{
				ID:         c.id,
				PDemand:    c.pDemand,
				Priority:   c.priority,
				ResponseCh: myResponseChan,
			}

			hubChan <- req

			status := <-myResponseChan

			if status.AllocatedMW < c.pDemand {
				_ = status.Reason
			}
		}
	}
}