package scrapper

import (
	"fmt"
	"strings"

	"github.com/G-shigod/metro_api/internal/models"
	"github.com/gocolly/colly/v2"
)

func CollyLauncher() ([]models.Metro, error) {
	url := "metroalmaty.kz"
	c := colly.NewCollector(
		colly.AllowedDomains(url),
		colly.MaxDepth(1),
	)

	stations := []models.Metro{}

	c.OnHTML("div.schedule__table-body", func(e *colly.HTMLElement) {
		station := e.ChildText(".schedule__table-body--cell.schedule__table-body--cell-1")
		rawTimes := e.ChildText(".schedule__table-body--cell.schedule__table-body--cell-2")
		times := strings.Fields(rawTimes)

		var toRayimbek, toBaurzhan string
		switch len(times) {
		case 1:
			toBaurzhan = times[0]
		case 2:
			toBaurzhan = times[0]
			toRayimbek = times[1]
		}

		stations = append(stations, models.Metro{
			Station:    station,
			ToBaurzhan: toBaurzhan,
			ToRayimbek: toRayimbek,
		})
	})

	err := c.Visit("https://metroalmaty.kz/ru/schedule")
	if err != nil {
		fmt.Printf("Failed to visit: %s, because of error: %s", url, err)
		return nil, err
	}
	return stations, nil
}
