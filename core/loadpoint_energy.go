package core

import "time"

// energyInterpolator fills the gaps between updates of a coarse energy counter with power x time
type energyInterpolator struct {
	updated time.Time
	counter float64 // last counter reading in Wh
	value   float64 // interpolated energy in Wh
	added   float64 // energy added since the last counter update in Wh
}

// update returns the interpolated energy. It never falls behind the counter and only decreases on counter reset.
func (e *energyInterpolator) update(now time.Time, counter, power float64) float64 {
	switch {
	case counter < e.counter:
		*e = energyInterpolator{}
	case counter > e.counter:
		e.added = 0
	case !e.updated.IsZero():
		e.added += max(power, 0) * now.Sub(e.updated).Hours()
	}

	e.updated = now
	e.counter = counter
	e.value = max(e.value, counter+e.added)

	return e.value
}
