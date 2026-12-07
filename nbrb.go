package main

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"
)

type NBRB struct {
	APIURL string
}

func (n NBRB) Get(currencyCode string) (Currency, error) {
	requestURL := fmt.Sprintf("%s/%s?parammode=2", n.APIURL, url.PathEscape(currencyCode))

	resp, err := http.Get(requestURL)
	if err != nil {
		return Currency{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return Currency{}, ErrCurrencyNotSupported
	}

	var cur Currency

	if err := json.UnmarshalRead(resp.Body, &cur); err != nil {
		return Currency{}, err
	}

	return cur, nil
}
