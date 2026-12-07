package main

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Cache struct {
	CacheDir string
}

func (c Cache) Get(currencyCode string) (Currency, error) {
	cachePath := c.currencyCachePath(currencyCode)

	cacheFile, err := os.Open(cachePath)
	if err != nil {
		return Currency{}, err
	}
	defer cacheFile.Close()

	var cur Currency

	if err := json.UnmarshalRead(cacheFile, &cur); err != nil {
		return Currency{}, err
	}

	return cur, nil
}

func (c Cache) Save(cur Currency) error {
	if c.CacheDir == "" {
		return nil
	}

	cachePath := c.currencyCachePath(cur.Code)

	cacheFile, err := os.OpenFile(cachePath, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer cacheFile.Close()

	if err := json.MarshalWrite(cacheFile, cur); err != nil {
		return err
	}

	return nil
}

func (c Cache) Valid(currencyCode string) bool {
	if c.CacheDir == "" {
		return false
	}

	cachePath := c.currencyCachePath(currencyCode)

	cacheFile, err := os.Open(cachePath)
	if err != nil {
		return false
	}
	defer cacheFile.Close()

	info, err := cacheFile.Stat()
	if err != nil {
		return false
	}

	lastUpdated := info.ModTime()

	loc, err := time.LoadLocation("Europe/Minsk")
	if err != nil {
		loc = time.FixedZone("UTC+3", 3*60*60)
	}

	// Данные через API Национального банка обновляются не позднее 00:00 (UTC+3)
	resetTime := time.Date(lastUpdated.Year(), lastUpdated.Month(), lastUpdated.Day()+1, 0, 0, 0, 0, loc)

	return time.Now().Before(resetTime)
}

func (c Cache) currencyCachePath(currencyCode string) string {
	return filepath.Join(c.CacheDir, strings.ToUpper(currencyCode)+".json")
}
