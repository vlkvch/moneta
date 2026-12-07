package main

import "errors"

type Currency struct {
	Code  string  `json:"Cur_Abbreviation"`
	Scale int     `json:"Cur_Scale"`
	Rate  float64 `json:"Cur_OfficialRate"`
}

var ErrCurrencyNotSupported = errors.New("currency is not supported")
