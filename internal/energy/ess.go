package energy

type Battery struct {
	capacityMW float64
	currentMW  float64
}

func NewBattery(capacity float64) *Battery {
	return &Battery{capacityMW: capacity, currentMW: capacity / 2}
}

func (b *Battery) Charge(mw float64) float64 {
	freeSpace := b.capacityMW - b.currentMW
	if mw > freeSpace {
		b.currentMW = b.capacityMW
		return freeSpace
	}
	b.currentMW += mw
	return mw
}

func (b *Battery) Discharge(mw float64) float64 {
	if b.currentMW < mw {
		available := b.currentMW
		b.currentMW = 0
		return available
	}
	b.currentMW -= mw
	return mw
}

func (b *Battery) GetSoC() float64 {
	return b.currentMW / b.capacityMW
}