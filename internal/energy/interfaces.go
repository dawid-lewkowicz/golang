package energy

type EnergySource interface { // farmy OZE, węgiel itp.
	Generate() float64              // zwraca ile prądu daje w konkretnym momencie
	SetCurtailment(limitMW float64) // ogranicza produkcję z OZE, gdy mamy za dużo prądu w sieci
	Start()                         // rozpala piec węglowy
	Stop()                          // wygasza piec
	IsOn() bool
}

type EnergyStorage interface {
	Charge(mw float64) float64    // ładuje baterię i zwraca ile faktycznie weszło (bo może być pełna)
	Discharge(mw float64) float64 // rozładowuje baterię i zwraca ile dało radę wyciągnąć (bo może być pusta)
	GetSoC() float64              // zwraca stan naładowania (od 0.0 do 1.0)
}