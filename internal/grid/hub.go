package grid

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"grid-simulator/internal/energy"
	"grid-simulator/internal/logger"
	"grid-simulator/internal/types"
)

type Hub struct {
	forecastChan <-chan types.ForecastReport
	demandChan   <-chan types.DemandReport
	battery      energy.EnergyStorage
	oze          energy.EnergySource
	coal         energy.EnergySource
	logger       logger.DataLogger
}

func NewHub(forecast <-chan types.ForecastReport, demand <-chan types.DemandReport, bat energy.EnergyStorage, oze energy.EnergySource, coal energy.EnergySource, log logger.DataLogger) *Hub {
	return &Hub{
		forecastChan: forecast,
		demandChan:   demand,
		battery:      bat,
		oze:          oze,
		coal:         coal,
		logger:       log,
	}
}

func (h *Hub) Run(ctx context.Context, wg *sync.WaitGroup) {
	// nie ważne co się stało w tej funkcji, na koniec ma wię wykonać Done()
	defer wg.Done()
	
	ticker := time.NewTicker(types.GridStep)
	defer ticker.Stop()

	var currentDemands []types.DemandReport
	simStep := 0 

	for {
		select {
		case <-ctx.Done():
			return

		case req := <-h.demandChan:
			currentDemands = append(currentDemands, req)

		case forecast := <-h.forecastChan:
			if forecast.TrendDeltaMW < -10.0 && !h.coal.IsOn() {
				fmt.Println("[HUB] Odpalam węgiel.")
				h.coal.Start()
			}

		case <-ticker.C:
			if len(currentDemands) < 3 {
				continue
			}

			totalDemand := 0.0
			for _, d := range currentDemands {
				totalDemand += d.PDemand
			}

			totalSupply := h.oze.Generate() + h.coal.Generate()
			balance := totalSupply - totalDemand

			if balance > 0 {
				h.battery.Charge(balance)
				
				if h.battery.GetSoC() > 0.9 && h.coal.IsOn() {
					fmt.Println("[HUB] Bateria pełna. Gaszę piec")
					h.coal.Stop()
				}

				for _, req := range currentDemands {
					req.ResponseCh <- types.SupplyStatus{AllocatedMW: req.PDemand, Reason: "OK"}
				}
			} else {
				shortage := -balance
				discharged := h.battery.Discharge(shortage)
				remainingShortage := shortage - discharged

				if remainingShortage > 0 {
					sort.Slice(currentDemands, func(i, j int) bool {
						return currentDemands[i].Priority > currentDemands[j].Priority
					})

					for _, req := range currentDemands {
						if remainingShortage > 0 && req.Priority > types.PriorityCritical {
							// ograniczenie przyznanego prądu z powodu zabyt dużego zapotrzebowania sieci
							req.ResponseCh <- types.SupplyStatus{AllocatedMW: 0, Reason: "LoadShed"}
							remainingShortage -= req.PDemand
						} else {
							req.ResponseCh <- types.SupplyStatus{AllocatedMW: req.PDemand, Reason: "OK"}
						}
					}
					fmt.Println("[HUB] Load Shedding.")
				} else {
					for _, req := range currentDemands {
						req.ResponseCh <- types.SupplyStatus{AllocatedMW: req.PDemand, Reason: "OK (Magazyn)"}
					}
				}
			}

			simDay := (simStep / 24) + 1
			simHour := simStep % 24
			
			fmt.Printf("[SIEC] Dzień %d, Godz: %02d:00 | Zapotrzebowanie: %.1f MW | Produkcja: %.1f MW | Stan naładowania: %.0f%%\n", 
				simDay, simHour, totalDemand, totalSupply, h.battery.GetSoC()*100)
			
			logRecord := []string{
				fmt.Sprintf("%d", simDay),
				fmt.Sprintf("%d", simHour),
				fmt.Sprintf("%.1f", totalDemand),
				fmt.Sprintf("%.1f", totalSupply),
				fmt.Sprintf("%.0f", h.battery.GetSoC()*100),
			}
			h.logger.Log(logRecord)			

			currentDemands = currentDemands[:0]
			simStep++
		}
	}
}