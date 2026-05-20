package energy

type CoalPlant struct {
	maxPower float64
	isOn     bool
	warming  int
}

func NewCoalPlant(power float64) *CoalPlant {
	return &CoalPlant{maxPower: power, isOn: false}
}

func (c *CoalPlant) Start() {
	if !c.isOn && c.warming == 0 {
		c.warming = 3
	}
}

func (c *CoalPlant) Stop() {
	c.isOn = false
	c.warming = 0
}

func (c *CoalPlant) IsOn() bool {
	return c.isOn || c.warming > 0
}

func (c *CoalPlant) Generate() float64 {
	if c.warming > 0 {
		c.warming--
		if c.warming == 0 {
			c.isOn = true
		}
		return c.maxPower * 0.5
	}
	if c.isOn {
		return c.maxPower
	}
	return 0
}

func (c *CoalPlant) SetCurtailment(limit float64) {
	// funkcja wymagana przez interface ale nie ma zastosowania w piecu węglowym(tylko w np. wiatrakach)
}