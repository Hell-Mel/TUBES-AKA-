package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"
)

// BenchmarkRow menyimpan hasil perbandingan waktu eksekusi per ukuran masukan
type BenchmarkRow struct {
	InputSize int
	Scenario  string
	Steps     int
	IterNs    float64
	RecNs     float64
}

var sink int // Mencegah compiler Go menghapus pemanggilan fungsi saat benchmark

// benchmark mengukur rata-rata waktu eksekusi Iteratif vs Rekursif (nanoseconds)
func benchmark(arr []ChargingSession, target float64, attr, repeat int) (float64, float64, int) {
	var idx, steps int

	// Warm-up cache CPU
	sink, _ = binarySearchIteratif(arr, target, attr)
	sink, _ = binarySearchRekursif(arr, target, 0, len(arr)-1, attr, 0)

	// Pengukuran Iteratif
	start := time.Now()
	for i := 0; i < repeat; i++ {
		idx, steps = binarySearchIteratif(arr, target, attr)
		sink = idx
	}
	iterNs := float64(time.Since(start).Nanoseconds()) / float64(repeat)

	// Pengukuran Rekursif
	start = time.Now()
	for i := 0; i < repeat; i++ {
		idx, _ = binarySearchRekursif(arr, target, 0, len(arr)-1, attr, 0)
		sink = idx
	}
	recNs := float64(time.Since(start).Nanoseconds()) / float64(repeat)

	return iterNs, recNs, steps
}

// tampilkanTabelDanGrafik mencetak tabel, grafik batang terminal, dan menyimpan grafik HTML
func tampilkanTabelDanGrafik(rows []BenchmarkRow, fileHTML, judul string) {
	fmt.Println("\n============================================================================")
	fmt.Println("          TABEL PERBANDINGAN RUNNING TIME (ITERATIF VS REKURSIF)")
	fmt.Println("============================================================================")
	fmt.Printf("%-9s | %-10s | %-7s | %-14s | %-14s | %-9s\n",
		"Input (N)", "Skenario", "Langkah", "Iteratif (ns)", "Rekursif (ns)", "Rasio R/I")
	fmt.Println(strings.Repeat("-", 76))

	maxNs := 1.0
	for _, r := range rows {
		ratio := 0.0
		if r.IterNs > 0 {
			ratio = r.RecNs / r.IterNs
		}
		fmt.Printf("%-9d | %-10s | %-7d | %-14.2f | %-14.2f | %-8.2fx\n",
			r.InputSize, r.Scenario, r.Steps, r.IterNs, r.RecNs, ratio)
		maxNs = math.Max(maxNs, math.Max(r.IterNs, r.RecNs))
	}

	fmt.Println("\n=== GRAFIK PERBANDINGAN RUNNING TIME DI TERMINAL (NANOSECONDS) ===")
	for _, r := range rows {
		iLen := int(math.Max(1, math.Round((r.IterNs/maxNs)*35)))
		rLen := int(math.Max(1, math.Round((r.RecNs/maxNs)*35)))
		fmt.Printf("N=%-5d | Iter: %-35s %.2f ns\n", r.InputSize, strings.Repeat("#", iLen), r.IterNs)
		fmt.Printf("        | Reku: %-35s %.2f ns\n", strings.Repeat("=", rLen), r.RecNs)
	}
	fmt.Println("Legenda: # = Iteratif  |  = = Rekursif")

	if err := simpanGrafikHTML(fileHTML, rows, judul); err == nil {
		fmt.Printf("\n[OK] Grafik garis visual dibuat: %s (klik 2x file ini untuk buka di browser)\n", fileHTML)
	}
}

// simpanGrafikHTML menghasilkan grafik garis SVG murni 100% offline
func simpanGrafikHTML(filename string, rows []BenchmarkRow, judul string) error {
	if len(rows) == 0 {
		return nil
	}
	const (
		w, h                   = 820.0, 420.0
		padL, padR, padT, padB = 75.0, 40.0, 50.0, 70.0
		plotW, plotH           = w - padL - padR, h - padT - padB
	)
	maxY := 1.0
	for _, r := range rows {
		maxY = math.Max(maxY, math.Max(r.IterNs, r.RecNs))
	}
	maxY = math.Max(10, math.Ceil(maxY*1.15/10.0)*10.0)

	var grid, iPts, rPts, dots, xLab, tRows strings.Builder
	for i := 0; i <= 5; i++ {
		val := (maxY / 5.0) * float64(i)
		y := padT + plotH - (val/maxY)*plotH
		grid.WriteString(fmt.Sprintf(
			`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#e2e8f0" stroke-dasharray="4,4"/>`+
				`<text x="%.1f" y="%.1f" text-anchor="end" font-size="12" fill="#475569">%.1f</text>`,
			padL, y, w-padR, y, padL-10, y+4, val))
	}

	for i, r := range rows {
		x := padL + plotW/2.0
		if len(rows) > 1 {
			x = padL + (float64(i)/float64(len(rows)-1))*plotW
		}
		yI := padT + plotH - (r.IterNs/maxY)*plotH
		yR := padT + plotH - (r.RecNs/maxY)*plotH
		iPts.WriteString(fmt.Sprintf("%.1f,%.1f ", x, yI))
		rPts.WriteString(fmt.Sprintf("%.1f,%.1f ", x, yR))

		dots.WriteString(fmt.Sprintf(
			`<circle cx="%.1f" cy="%.1f" r="5" fill="#1d4ed8"/>`+
				`<text x="%.1f" y="%.1f" text-anchor="middle" font-size="11" font-weight="bold" fill="#1d4ed8">%.1f</text>`+
				`<rect x="%.1f" y="%.1f" width="10" height="10" fill="#dc2626"/>`+
				`<text x="%.1f" y="%.1f" text-anchor="middle" font-size="11" font-weight="bold" fill="#dc2626">%.1f</text>`,
			x, yI, x, yI+18, r.IterNs, x-5, yR-5, x, yR-10, r.RecNs))
		xLab.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="middle" font-size="12" fill="#334155">%d</text>`,
			x, h-padB+22, r.InputSize))

		ratio := 0.0
		if r.IterNs > 0 {
			ratio = r.RecNs / r.IterNs
		}
		tRows.WriteString(fmt.Sprintf(`<tr><td>%d</td><td>%s</td><td>%d</td><td>%.2f ns</td><td>%.2f ns</td><td>%.2fx</td></tr>`,
			r.InputSize, r.Scenario, r.Steps, r.IterNs, r.RecNs, ratio))
	}

	html := fmt.Sprintf(`<!DOCTYPE html><html lang="id"><head><meta charset="UTF-8"><title>%s</title>
<style>body{font-family:Segoe UI,Arial,sans-serif;background:#f8fafc;margin:30px;color:#1e293b}
.card{max-width:880px;margin:auto;background:#fff;padding:24px;border-radius:12px;box-shadow:0 4px 14px rgba(0,0,0,.08)}
table{width:100%%;border-collapse:collapse;margin-top:20px;font-size:14px}
th,td{border:1px solid #cbd5e1;padding:8px;text-align:center}th{background:#1e3a8a;color:#fff}tr:nth-child(even){background:#f1f5f9}</style>
</head><body><div class="card"><h2>%s</h2>
<p style="color:#64748b;margin-top:-10px">Dataset: ev_charging_patterns.csv | DS-49-02 (FTS)</p>
<svg width="100%%" viewBox="0 0 %.0f %.0f" xmlns="http://www.w3.org/2000/svg">%s
<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#334155" stroke-width="2"/>
<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#334155" stroke-width="2"/>
<polyline fill="none" stroke="#1d4ed8" stroke-width="3" points="%s"/>
<polyline fill="none" stroke="#dc2626" stroke-width="3" stroke-dasharray="7,5" points="%s"/>%s%s
<text x="%.1f" y="%.1f" text-anchor="middle" font-size="13" font-weight="bold">Ukuran Masukan (N Sesi)</text>
<text x="20" y="%.1f" text-anchor="middle" font-size="13" font-weight="bold" transform="rotate(-90 20 %.1f)">Running Time (ns)</text>
<rect x="%.1f" y="12" width="14" height="4" fill="#1d4ed8"/><text x="%.1f" y="18" font-size="12">Iteratif</text>
<rect x="%.1f" y="12" width="14" height="4" fill="#dc2626"/><text x="%.1f" y="18" font-size="12">Rekursif</text>
</svg><table><thead><tr><th>Input (N)</th><th>Skenario</th><th>Langkah</th><th>Iteratif</th><th>Rekursif</th><th>Rasio R/I</th></tr></thead>
<tbody>%s</tbody></table></div></body></html>`,
		judul, judul, w, h, grid.String(),
		padL, padT, padL, h-padB, padL, h-padB, w-padR, h-padB,
		iPts.String(), rPts.String(), dots.String(), xLab.String(),
		padL+plotW/2, h-15, padT+plotH/2, padT+plotH/2,
		padL, padL+20, padL+110, padL+130, tRows.String())
	return os.WriteFile(filename, []byte(html), 0644)
}

func simpanCSV(filename string, rows []BenchmarkRow) {
	var sb strings.Builder
	sb.WriteString("Input_Size,Skenario,Langkah,Iteratif_ns,Rekursif_ns\n")
	for _, r := range rows {
		sb.WriteString(fmt.Sprintf("%d,%s,%d,%.4f,%.4f\n",
			r.InputSize, r.Scenario, r.Steps, r.IterNs, r.RecNs))
	}
	_ = os.WriteFile(filename, []byte(sb.String()), 0644)
}
