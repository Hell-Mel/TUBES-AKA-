package main

import (
	"encoding/csv"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

// ChargingSession merepresentasikan satu baris data dari ev_charging_patterns.csv
type ChargingSession struct {
	UserID         string
	VehicleModel   string
	EnergyConsumed float64 // Kolom 7: Energy Consumed (kWh)
	SoCStart       float64 // Kolom 13: State of Charge (Start %)
	SoCEnd         float64 // Kolom 14: State of Charge (End %)
	ChargerType    string  // Kolom 18: Charger Type
}

// loadDataset membaca ev_charging_patterns.csv dan melewati baris dengan nilai kosong
func loadDataset(filename string) ([]ChargingSession, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, err
	}

	var data []ChargingSession
	for i := 1; i < len(records); i++ {
		r := records[i]
		if len(r) < 19 {
			continue
		}
		energy, e1 := strconv.ParseFloat(strings.TrimSpace(r[7]), 64)
		socS, e2 := strconv.ParseFloat(strings.TrimSpace(r[13]), 64)
		socE, e3 := strconv.ParseFloat(strings.TrimSpace(r[14]), 64)
		if e1 != nil || e2 != nil || e3 != nil {
			continue // Lewati 66 baris kosong pada Energy Consumed
		}
		data = append(data, ChargingSession{
			UserID:         r[0],
			VehicleModel:   r[1],
			EnergyConsumed: math.Round(energy*100) / 100, // 2 desimal agar mudah dicari
			SoCStart:       math.Round(socS*100) / 100,
			SoCEnd:         math.Round(socE*100) / 100,
			ChargerType:    r[18],
		})
	}
	return data, nil
}

// getAttr mengambil nilai atribut kunci pencarian (1=Energy, 2=SoC Start, 3=SoC End)
func getAttr(s ChargingSession, attr int) float64 {
	if attr == 2 {
		return s.SoCStart
	} else if attr == 3 {
		return s.SoCEnd
	}
	return s.EnergyConsumed
}

func getAttrName(attr int) string {
	if attr == 2 {
		return "State of Charge Start (%)"
	} else if attr == 3 {
		return "State of Charge End (%)"
	}
	return "Energy Consumed (kWh)"
}

// prepareData mengambil N data dari dataset lalu mengurutkannya (prasyarat Binary Search)
func prepareData(all []ChargingSession, n, attr int) []ChargingSession {
	res := make([]ChargingSession, n)
	for i := 0; i < n; i++ {
		res[i] = all[i%len(all)]
	}
	sort.Slice(res, func(i, j int) bool {
		return getAttr(res[i], attr) < getAttr(res[j], attr)
	})
	return res
}
