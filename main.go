package main

import (
	"fmt"
	"sort"
	"time"
)

func main() {
	allData, err := loadDataset("ev_charging_patterns.csv")
	if err != nil {
		fmt.Printf("ERROR: Gagal membuka 'ev_charging_patterns.csv': %v\n", err)
		fmt.Println("Pastikan file ev_charging_patterns.csv berada di folder yang sama dengan proyek ini.")
		return
	}
	const repeat = 100000

	for {
		fmt.Println("\n============================================================================")
		fmt.Printf("  TUBES AKA — BINARY SEARCH O(log n) | Dataset Valid: %d Sesi EV\n", len(allData))
		fmt.Println("============================================================================")
		fmt.Println("  [1] Pencarian Sesi EV (Pilih: Iteratif / Rekursif | Nilai & Rentang Target)")
		fmt.Println("  [2] Uji Perbandingan Custom Input Size (Tabel + Grafik Terminal & HTML)")
		fmt.Println("  [3] Benchmark Multi-Ukuran Otomatis (N = 1 s.d. 1254 | Best & Worst Case)")
		fmt.Println("  [0] Keluar")
		fmt.Print("Pilih menu [0-3]: ")

		var menu int
		if _, err := fmt.Scan(&menu); err != nil {
			var dump string
			fmt.Scan(&dump)
			continue
		}
		if menu == 0 {
			fmt.Println("Program selesai.")
			break
		}

		switch menu {
		case 1:
			jalankanPencarian(allData)
		case 2:
			jalankanBenchmarkCustom(allData, repeat)
		case 3:
			jalankanBenchmarkOtomatis(allData, repeat)
		}
	}
}

func jalankanPencarian(allData []ChargingSession) {
	var metode, attr, jenis, n int
	fmt.Print("Pilih algoritma (1=Iteratif, 2=Rekursif): ")
	fmt.Scan(&metode)
	fmt.Print("Pilih atribut (1=Energy Consumed kWh, 2=SoC Start %, 3=SoC End %): ")
	fmt.Scan(&attr)
	fmt.Printf("Masukkan Input Size N (maks dataset riil %d): ", len(allData))
	fmt.Scan(&n)
	if n <= 0 {
		n = 100
	}

	data := prepareData(allData, n, attr)
	fmt.Printf("\nData terurut berdasarkan %s -> Min: %.2f | Tengah: %.2f | Max: %.2f\n",
		getAttrName(attr), getAttr(data[0], attr), getAttr(data[n/2], attr), getAttr(data[n-1], attr))
	fmt.Print("Jenis pencarian (1=Nilai Target Spesifik, 2=Rentang Target [Min-Max]): ")
	fmt.Scan(&jenis)

	if jenis == 1 {
		var target float64
		fmt.Print("Masukkan nilai target (2 desimal, misal nilai tengah di atas): ")
		fmt.Scan(&target)

		var idx, steps int
		start := time.Now()
		if metode == 2 {
			idx, steps = binarySearchRekursif(data, target, 0, len(data)-1, attr, 0)
		} else {
			idx, steps = binarySearchIteratif(data, target, attr)
		}
		dur := time.Since(start).Nanoseconds()

		if idx != -1 {
			s := data[idx]
			fmt.Printf("DITEMUKAN di indeks %d | %s (%s) | Energy: %.2f kWh | SoC: %.2f%%->%.2f%% | Langkah: %d | Waktu: %d ns\n",
				idx, s.UserID, s.VehicleModel, s.EnergyConsumed, s.SoCStart, s.SoCEnd, steps, dur)
		} else {
			fmt.Printf("TIDAK DITEMUKAN | Langkah: %d | Waktu: %d ns\n", steps, dur)
		}
		return
	}

	var minV, maxV float64
	fmt.Print("Masukkan batas bawah (Min) & batas atas (Max), pisahkan spasi: ")
	fmt.Scan(&minV, &maxV)
	if minV > maxV {
		minV, maxV = maxV, minV
	}

	var sIdx, eIdx, steps int
	start := time.Now()
	if metode == 2 {
		sIdx, eIdx, steps = rangeSearchRekursif(data, minV, maxV, attr)
	} else {
		sIdx, eIdx, steps = rangeSearchIteratif(data, minV, maxV, attr)
	}
	dur := time.Since(start).Nanoseconds()

	if sIdx <= eIdx && sIdx < len(data) {
		total := eIdx - sIdx + 1
		fmt.Printf("DITEMUKAN %d sesi (indeks %d s.d. %d) | Langkah: %d | Waktu: %d ns\n",
			total, sIdx, eIdx, steps, dur)
		for i := sIdx; i <= eIdx && i < sIdx+5; i++ {
			s := data[i]
			fmt.Printf("  - %s | %-12s | Energy: %6.2f kWh | SoC: %5.2f%% -> %5.2f%%\n",
				s.UserID, s.VehicleModel, s.EnergyConsumed, s.SoCStart, s.SoCEnd)
		}
		if total > 5 {
			fmt.Printf("  ... dan %d sesi lainnya.\n", total-5)
		}
	} else {
		fmt.Printf("Tidak ada sesi pada rentang [%.2f, %.2f] | Langkah: %d\n", minV, maxV, steps)
	}
}

func jalankanBenchmarkCustom(allData []ChargingSession, repeat int) {
	var count, attr, skenario int
	fmt.Print("Pilih atribut (1=Energy Consumed, 2=SoC Start, 3=SoC End): ")
	fmt.Scan(&attr)
	fmt.Print("Pilih skenario (1=Worst Case, 2=Best Case): ")
	fmt.Scan(&skenario)
	fmt.Print("Jumlah variasi Input Size (contoh: 4): ")
	fmt.Scan(&count)
	if count <= 0 {
		count = 1
	}

	sizes := make([]int, count)
	for i := 0; i < count; i++ {
		fmt.Printf("  Input Size ke-%d: ", i+1)
		fmt.Scan(&sizes[i])
		if sizes[i] <= 0 {
			sizes[i] = 10
		}
	}
	sort.Ints(sizes)

	var rows []BenchmarkRow
	for _, n := range sizes {
		data := prepareData(allData, n, attr)
		target, label := -999.0, "Worst Case"
		if skenario == 2 {
			target, label = getAttr(data[(n-1)/2], attr), "Best Case"
		}
		iNs, rNs, steps := benchmark(data, target, attr, repeat)
		rows = append(rows, BenchmarkRow{n, label, steps, iNs, rNs})
	}
	tampilkanTabelDanGrafik(rows, "grafik_custom.html", "Perbandingan Running Time Binary Search (Custom Input Size)")
}

func jalankanBenchmarkOtomatis(allData []ChargingSession, repeat int) {
	var attr int
	fmt.Print("Pilih atribut benchmark (1=Energy Consumed, 2=SoC Start, 3=SoC End): ")
	fmt.Scan(&attr)

	sizes := []int{1, 10, 50, 100, 250, 500, 1000, len(allData)}
	var bestRows, worstRows []BenchmarkRow

	fmt.Println("\nMenjalankan benchmark multi-ukuran (rata-rata 100.000 eksekusi)...")
	for _, n := range sizes {
		data := prepareData(allData, n, attr)
		bI, bR, bS := benchmark(data, getAttr(data[(n-1)/2], attr), attr, repeat)
		bestRows = append(bestRows, BenchmarkRow{n, "Best Case", bS, bI, bR})

		wI, wR, wS := benchmark(data, -999.0, attr, repeat)
		worstRows = append(worstRows, BenchmarkRow{n, "Worst Case", wS, wI, wR})
	}

	fmt.Println("\n>>> SKENARIO TERBAIK (BEST CASE — O(1)) <<<")
	tampilkanTabelDanGrafik(bestRows, "grafik_best_case.html", "Binary Search Running Time — Best Case O(1)")

	fmt.Println("\n>>> SKENARIO TERBURUK (WORST CASE — O(log n)) <<<")
	tampilkanTabelDanGrafik(worstRows, "grafik_worst_case.html", "Binary Search Running Time — Worst Case O(log n)")

	allRows := make([]BenchmarkRow, 0, len(bestRows)+len(worstRows))
	allRows = append(allRows, bestRows...)
	allRows = append(allRows, worstRows...)
	simpanCSV("hasil_benchmark.csv", allRows)
	fmt.Println("[OK] Data lengkap disimpan ke: hasil_benchmark.csv")
}
