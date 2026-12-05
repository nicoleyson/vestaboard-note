// Package sunscene renders color art for the next sunrise or sunset.
package sunscene

import (
	"context"
	"time"

	"github.com/nicoleyson/vestaboard-note/internal/layout"
	"github.com/nicoleyson/vestaboard-note/internal/sunapi"
)

const (
	cols = layout.Cols
	rows = layout.Rows
)

const ()

// sunRow maps 0–1 daylight progress to a board row (0=top, 2=bottom).
// The sun sits at the bottom near dawn/dusk, rises to mid-sky through the
// morning, and reaches the top row only around solar noon.
func sunRow(progress float64) int {
	switch {
	case progress < 0.15 || progress > 0.85:
		return 2
	case progress < 0.35 || progress > 0.65:
		return 1
	default:
		return 0
	}
}

func rowColor(r, sr int, progress float64) int {
	switch {
	case progress < 0.05 || progress > 0.97:
		if r == sr {
			return layout.Red
		}
		return layout.Black
	case progress < 0.25 || progress > 0.75:
		switch r {
		case 0:
			return layout.Violet
		case 1:
			return layout.Orange
		default:
			return layout.Red
		}
	case progress < 0.35 || progress > 0.65:
		if r == 0 {
			return layout.Blue
		}
		return layout.Orange
	default:
		if r < 2 {
			return layout.Blue
		}
		return layout.Orange
	}
}

func renderDay(progress float64) [3]string {
	sr := sunRow(progress)

	var g layout.Codes
	for r := 0; r < rows; r++ {
		c := rowColor(r, sr, progress)
		for col := 0; col < cols; col++ {
			g[r][col] = c
		}
	}

	g[sr][7] = layout.Yellow
	g[sr][6] = layout.Orange
	g[sr][8] = layout.Orange

	return g.Lines()
}

// nightRowColor maps row index, moon row, and night progress to a sky color.
// The moon row always gets violet so the white disc reads clearly against it.
func nightRowColor(r, mr int, progress float64) int {
	if r == mr {
		return layout.Violet
	}
	if r < mr {
		if progress < 0.20 || progress > 0.80 {
			return layout.Violet
		}
		return layout.Black
	}
	return layout.Violet
}

func renderNight(progress float64) [3]string {
	mr := sunRow(progress)

	var g layout.Codes
	for r := 0; r < rows; r++ {
		c := nightRowColor(r, mr, progress)
		for col := 0; col < cols; col++ {
			g[r][col] = c
		}
	}

	g[mr][7] = layout.White
	g[mr][6] = layout.Violet
	g[mr][8] = layout.Violet

	return g.Lines()
}

// Fetch renders art for the next sunrise or sunset at lat/lon.
func Fetch(ctx context.Context, lat, lon float64) ([3]string, error) {
	now := time.Now()
	rise, set, err := sunapi.FetchTimes(ctx, lat, lon, now)
	if err != nil {
		return [3]string{}, err
	}

	if now.After(rise) && now.Before(set) {
		dayLen := set.Sub(rise).Seconds()
		elapsed := now.Sub(rise).Seconds()
		return renderDay(elapsed / dayLen), nil
	}

	var nightStart, nextRise time.Time
	if now.Before(rise) {
		yesterday := now.AddDate(0, 0, -1)
		_, nightStart, err = sunapi.FetchTimes(ctx, lat, lon, yesterday)
		if err != nil {
			// Today's times are known, so degrade to a mid-night scene
			// rather than failing.
			return renderNight(0.5), nil
		}
		nextRise = rise
	} else {
		nightStart = set
		tomorrow := now.AddDate(0, 0, 1)
		nextRise, _, err = sunapi.FetchTimes(ctx, lat, lon, tomorrow)
		if err != nil {
			return renderNight(0.5), nil
		}
	}

	nightLen := nextRise.Sub(nightStart).Seconds()
	if nightLen <= 0 {
		return renderNight(0.5), nil
	}
	elapsed := now.Sub(nightStart).Seconds()
	progress := min(max(elapsed/nightLen, 0), 1)
	return renderNight(progress), nil
}
