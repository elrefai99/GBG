package main

import (
	"encoding/json"
	"fmt"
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

type Weather struct {
	Location LocationStruct `json:"location"`
	Current  CurrentStruct  `json:"current"`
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

	fmt.Println(item)
}
