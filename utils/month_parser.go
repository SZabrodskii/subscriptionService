package utils

import (
	"fmt"
	"go.uber.org/fx"
	"strings"
	"time"
)

type MonthParser interface {
	Parse(string) (time.Time, error)
}

type monthParser struct{}

func NewMonthParser() MonthParser { return &monthParser{} }

func (p *monthParser) Parse(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	layouts := []string{
		"2006-01",
		"01-2006",
		"2006-01-02",
	}

	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			t = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("invalid start_date format (use YYYY-MM, MM-YYYY or YYYY-MM-DD)")
}

func Module() fx.Option {
	return fx.Provide(NewMonthParser)
}
