package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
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

type Weather struct {
	Location LocationStruct `json:"location"`
	Current  CurrentStruct  `json:"current"`
}

func main() {
	res, err := http.Get("http://api.weatherapi.com/v1/forecast.json?key=46ed106ead784716bab64650262204&q=Banha&days=1&aqi=no&alerts=no")

	if err != nil {
		log.Fatal(err)
		return
	}

	defer res.Body.Close()

	if res.StatusCode != 200 {
		log.Fatalf("status code: %d", res.StatusCode)
		return
	}

	body, err := io.ReadAll(res.Body)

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

	fmt.Println(item)
}
