package main

import (
	"fmt"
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

	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}
	return res.Body, nil
}
