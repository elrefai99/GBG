package main

import (
	"io"
	"log"
	"net/http"
)

func GetWeather() (io.ReadCloser, error) {
	res, err := http.Get("http://api.weatherapi.com/v1/forecast.json?key=46ed106ead784716bab64650262204&q=Banha&days=1&aqi=no&alerts=no")

	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	defer res.Body.Close()
	if res.StatusCode != 200 {
		log.Fatalf("status code: %d", res.StatusCode)
		return nil, err
	}
	return res.Body, nil
}
