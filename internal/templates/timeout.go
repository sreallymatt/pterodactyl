package templates

import (
	"fmt"
	"time"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

type Timeout struct {
	Page   *Page
	Schema model.Timeout
}

func (t *Timeout) Default() string {
	if t.Schema.Default == nil {
		return ""
	}

	duration := *t.Schema.Default
	for _, unit := range []struct {
		name     string
		duration time.Duration
	}{
		{
			duration: time.Hour,
			name:     "hour",
		},
		{
			duration: time.Minute,
			name:     "minute",
		},
		{
			duration: time.Second,
			name:     "second",
		},
	} {
		if duration != 0 && duration%unit.duration == 0 {
			count := duration / unit.duration
			name := unit.name
			if count > 1 {
				name += "s"
			}

			return fmt.Sprintf("%d %s", count, name)
		}
	}

	return duration.String()
}

func (t *Timeout) Action() string {
	switch t.Schema.Operation {
	case model.TimeoutCreate:
		return "creating"
	case model.TimeoutRead:
		return "retrieving"
	case model.TimeoutUpdate:
		return "updating"
	case model.TimeoutDelete:
		return "deleting"
	default:
		return "performing operations on"
	}
}
