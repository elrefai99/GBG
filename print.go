package main

import (
	"fmt"
	"os"
	"text/tabwriter"
)

func PrintResponse(items Weather) {
	tw := new(tabwriter.Writer).Init(os.Stdout, 0, 8, 2, ' ', 0)

	fmt.Fprintf(tw, "%v\t%v\t%v\t%v\t%v\t%v\t\n",
		"Date", "City", "Region", "Country", "Current(°C)", "Avg(°C)")
	fmt.Fprintf(tw, "%v\t%v\t%v\t%v\t%v\t%v\t\n",
		"----------", "----", "------", "-------", "-----------", "-------")

	day := items.Forecast.Forecastday[0]
	fmt.Fprintf(tw, "%v\t%v\t%v\t%v\t%.1f\t%.1f\t\n",
		day.Date,
		items.Location.Name,
		items.Location.Region,
		items.Location.Country,
		items.Current.TempC,
		day.Day.AvgtempC,
	)

	tw.Flush()
}
