package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const API_URL = "https://api.nbrb.by/exrates/rates"

var (
	quietOutput    = flag.Bool("quiet", false, "Display less output.")
	overwriteCache = flag.Bool("force", false, "Refresh cache.")
)

func init() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [option...] <currency code> <amount>\n\nOptions:\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()
}

func main() {
	cacheDir, err := cacheDir()
	if err != nil {
		os.Exit(1)
	}
	os.MkdirAll(cacheDir, 0755)

	nbrb := NBRB{API_URL}
	cache := Cache{cacheDir}

	args := flag.Args()
	if len(args) != 2 {
		flag.Usage()
		os.Exit(1)
	}

	var code string
	var amount float64

	// Поддержка аргументов в произвольном порядке: `moneta <сумма> <код валюты>` и `moneta <код валюты> <сумма>`
	for _, arg := range args {
		if value, err := strconv.ParseFloat(arg, 64); err != nil {
			code = arg
		} else {
			amount = value
		}
	}

	var cur Currency

	if !*overwriteCache && cache.Valid(code) {
		cur, err = cache.Get(code)
		if err != nil {
			fmt.Fprintf(os.Stderr, "moneta: error: %v\n", err)
			os.Exit(1)
		}
	} else {
		cur, err = nbrb.Get(code)
		if err != nil {
			fmt.Fprintf(os.Stderr, "moneta: error: %v\n", err)
			os.Exit(1)
		}
		cache.Save(cur)
	}

	amountFormatted := strconv.FormatFloat(amount, 'f', -1, 64)
	resultFormatted := strconv.FormatFloat((amount*cur.Rate)/float64(cur.Scale), 'f', 2, 64)

	if *quietOutput {
		fmt.Printf("%s BYN\n", resultFormatted)
	} else {
		fmt.Printf("%s %s = %s BYN\n", amountFormatted, cur.Code, resultFormatted)
	}
}

func cacheDir() (string, error) {
	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(userCacheDir, "moneta"), nil
}
