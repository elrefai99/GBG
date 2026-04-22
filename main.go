package main

import (
	"encoding/json"
	"io"
	"log"
)

type LocationStruct struct {
	Name    string `json:"name"`
	Region  string `json:"region"`
	Country string `json:"country"`
}

type ConditionStruct struct {
	Text string `json:"text"`
	Icon string `json:"icon"`
	Code int    `json:"code"`
}

type CurrentStruct struct {
	TempC     float64         `json:"temp_c"`
	Condition ConditionStruct `json:"condition"`
}

type forecastStruct struct {
	Forecastday []struct {
		Date string `json:"date"`
		Day  struct {
			MaxtempC  float64         `json:"maxtemp_c"`
			MintempC  float64         `json:"mintemp_c"`
			AvgtempC  float64         `json:"avgtemp_c"`
			Condition ConditionStruct `json:"condition"`
		} `json:"day"`
		Astro struct {
			Sunrise string `json:"sunrise"`
			Sunset  string `json:"sunset"`
		} `json:"astro"`
	} `json:"forecastday"`
}

type Weather struct {
	Location LocationStruct `json:"location"`
	Current  CurrentStruct  `json:"current"`
	Forecast forecastStruct `json:"forecast"`
}

func main() {
	res, err := GetWeather()

	if err != nil {
		log.Fatal(err)
		return
	}

	body, err := io.ReadAll(res)

	if err != nil {
		log.Fatal(err)
		return
	}

	var item Weather

	err = json.Unmarshal(body, &item)

	if err != nil {
		log.Fatal(err)
		return
	}
	PrintResponse(item)
	// fmt.Println(item)
}
