package weather

import (
	"context"
	"fmt"
	"sync"

	"grid-simulator/internal/types"
)

type Broadcaster struct {
	sourceChan  <-chan types.WeatherData          // kanał, z którego czytamy surowe dane
	subscribers []chan<- types.WeatherData        // lista rur do naszych odbiorców
	addChan     chan chan<- types.WeatherData     // kanał do dodawania subskrybentów
}

func NewBroadcaster(source <-chan types.WeatherData) *Broadcaster { // tworzy nową instancję dystrybutora
	return &Broadcaster{
		sourceChan:  source,
		subscribers: make([]chan<- types.WeatherData, 0),
		addChan:     make(chan chan<- types.WeatherData),
	}
}

func (b *Broadcaster) Subscribe(ch chan<- types.WeatherData) { // rejestrowanie nowego kanału (np farmy wiatrowej) w locie
	b.addChan <- ch 
}

func (b *Broadcaster) Run(ctx context.Context, wg *sync.WaitGroup) { // główna pętla Broadcastera
	defer wg.Done()
	fmt.Println("[WEATHER] Broadcaster uruchomiony.")

	for {
		select {
		case <-ctx.Done(): // zakończenie pracy
			fmt.Println("[WEATHER] Broadcaster kończy działanie")
			return

		case newSub := <-b.addChan: // dodawanie nowego subskrybenta
			b.subscribers = append(b.subscribers, newSub)

		case data := <-b.sourceChan: // odbiór danych pogodowych i ich rozgłaszanie
			b.broadcast(data)
		}
	}
}

func (b *Broadcaster) broadcast(data types.WeatherData) { // rozsyłanie danych po wszystkich subskrybentach
	for _, ch := range b.subscribers {
		select {
		case ch <- data:
			// paczka wysłana do subskrybenta
		default:
			// subskrybent zajęty -> porzucamy paczkę
			// powolny subskrybent nie blokuje całej sieci 
		}
	}
}