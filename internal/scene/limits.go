package scene

import (
	"fmt"
	"math"
	"regexp"
)

// Limits on what one description may ask for, so that a wrong or hostile file
// ends in a message and not in a full memory.
const (
	maxBytes  = 1 << 20
	maxParts  = 400
	maxPoints = 300
	maxRepeat = 120
	maxCoord  = 20000
	maxCanvas = 4096
)

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

// inRange refuses coordinates far outside any canvas.
func inRange(values ...float64) error {
	for _, v := range values {
		if math.IsNaN(v) || math.Abs(v) > maxCoord {
			return fmt.Errorf("number %g is out of range", v)
		}
	}
	return nil
}
