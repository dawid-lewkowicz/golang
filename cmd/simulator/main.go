package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"grid-simulator/internal/consumer"
	"grid-simulator/internal/energy"
	"grid-simulator/internal/grid"
	"grid-simulator/internal/logger"
	"grid-simulator/internal/types"
	"grid-simulator/internal/weather"
)

func main() {
	fmt.Println("[SYSTEM] Inicjalizacja symulatora")

	ctx, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\n[SYSTEM] Kończenie gorutyn")
		cancel()
	}()

	var wg sync.WaitGroup

	weatherDataChan := make(chan types.WeatherData, 100)
	hubDemandChan := make(chan types.DemandReport, 100)
	forecastChan := make(chan types.ForecastReport, 1)

	broadcaster := weather.NewBroadcaster(weatherDataChan)
	wg.Add(1)
	go broadcaster.Run(ctx, &wg)

	station := weather.NewStation(weatherDataChan)

	predWeatherChan := make(chan types.WeatherData)
	broadcaster.Subscribe(predWeatherChan)
	predictor := grid.NewPredictor(predWeatherChan, forecastChan)

	ozeWeatherChan := make(chan types.WeatherData)
	broadcaster.Subscribe(ozeWeatherChan)

	bat := energy.NewBattery(100.0)
	coal := energy.NewCoalPlant(80.0)
	farmaOZE := energy.NewOZEPlant(ozeWeatherChan, 120.0)

	csvLogger := logger.NewCsvLogger("logs/grid_history.csv")
	hub := grid.NewHub(forecastChan, hubDemandChan, bat, farmaOZE, coal, csvLogger)

	home := consumer.NewResidential("Osiedle", 25.0)
	factory := consumer.NewIndustrial("Fabryka", 60.0)
	hospital := consumer.NewCritical("Szpital", 15.0)

	wg.Add(1)
	go station.Run(ctx, &wg)

	wg.Add(1)
	go farmaOZE.Run(ctx, &wg)

	wg.Add(1)
	go predictor.Run(ctx, &wg)

	wg.Add(1)
	go hub.Run(ctx, &wg)

	wg.Add(1)
	go csvLogger.Start(ctx, &wg)

	wg.Add(1)
	go home.Run(ctx, &wg, hubDemandChan)

	wg.Add(1)
	go factory.Run(ctx, &wg, hubDemandChan)

	wg.Add(1)
	go hospital.Run(ctx, &wg, hubDemandChan)

	fmt.Println("[SYSTEM] Wszystkie komponenty wystartowały")
	
	wg.Wait() 
	fmt.Println("[SYSTEM] Zamykanie pliku logów")
}