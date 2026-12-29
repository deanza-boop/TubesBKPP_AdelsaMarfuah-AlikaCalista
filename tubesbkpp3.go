package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const rasioAmanCicilan = 0.30 // 30% dari sisa penghasilan

type Pengajuan struct {
	Nama         string
	Penghasilan  float64
	Pengeluaran  float64
	Pinjaman     float64
	Tenor        int
	BungaTahunan float64
	SisaGaji     float64
	BatasCicilan float64
	TotalBunga   float64
	TotalBayar   float64
	Angsuran     float64
	Status       string
	Alasan       string
}

func bacaBaris(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	teks, _ := reader.ReadString('\n')
	return strings.TrimSpace(teks)
}

func bacaNama(reader *bufio.Reader, prompt string) string {
	for {
		nama := bacaBaris(reader, prompt)
		if nama == "" {
			fmt.Println("  [!] Nama tidak boleh kosong.")
			continue
		}
		return nama
	}
}

func bacaFloat(reader *bufio.Reader, prompt string, harusPositif bool) float64 {
	for {
		raw := bacaBaris(reader, prompt)
		val, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
			fmt.Println("  [!] Masukkan angka yang valid tanpa pemisah ribuan (contoh: 5000000 atau 12.5).")
			continue
		}
		if harusPositif && val <= 0 {
			fmt.Println("  [!] Nilai harus lebih besar dari 0.")
			continue
		}
		if !harusPositif && val < 0 {
			fmt.Println("  [!] Nilai tidak boleh negatif.")
			continue
		}
		return val
	}
}

func bacaIntPositif(reader *bufio.Reader, prompt string) int {
	for {
		raw := bacaBaris(reader, prompt)
		val, err := strconv.Atoi(raw)
		if err != nil || val <= 0 {
			fmt.Println("  [!] Masukkan bilangan bulat lebih besar dari 0.")
			continue
		}
		return val
	}
}

func hitungSimulasi(p *Pengajuan) {
	p.SisaGaji = p.Penghasilan - p.Pengeluaran
	if p.SisaGaji > 0 {
		p.BatasCicilan = p.SisaGaji * rasioAmanCicilan
	} else {
		p.BatasCicilan = 0
	}

	// Rumus bunga flat
	p.TotalBunga = p.Pinjaman * (p.BungaTahunan / 100.0) * (float64(p.Tenor) / 12.0)
	p.TotalBayar = p.Pinjaman + p.TotalBunga
	p.Angsuran = p.TotalBayar / float64(p.Tenor)

	switch {
	case p.SisaGaji <= 0:
		p.Status = "TIDAK LAYAK"
		p.Alasan = "Sisa penghasilan tidak mencukupi (habis/defisit)"
	case p.Angsuran > p.BatasCicilan:
		p.Status = "TIDAK LAYAK"
		p.Alasan = fmt.Sprintf("Angsuran melebihi batas aman %.0f%% sisa gaji", rasioAmanCicilan*100)
	default:
		p.Status = "LAYAK"
		p.Alasan = "Angsuran masih dalam batas aman"
	}
}

func formatRupiah(nilai float64) string {
	negatif := nilai < 0
	if negatif {
		nilai = -nilai
	}

	str := fmt.Sprintf("%.2f", nilai)
	bagian := strings.Split(str, ".")
	bulat, desimal := bagian[0], bagian[1]

	var hasil strings.Builder
	panjang := len(bulat)
	for i, digit := range bulat {
		if i > 0 && (panjang-i)%3 == 0 {
			hasil.WriteByte('.')
		}
		hasil.WriteRune(digit)
	}

	if negatif && str != "0.00" {
		return fmt.Sprintf("-Rp %s,%s", hasil.String(), desimal)
	}
	return fmt.Sprintf("Rp %s,%s", hasil.String(), desimal)
}

func potongTeks(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-3]) + "..."
}

func cetakHasil(p Pengajuan) {
	fmt.Println("\n------------------------------------------------")
	fmt.Printf("  Hasil Simulasi     : %s\n", p.Nama)
	fmt.Println("------------------------------------------------")
	fmt.Printf("  Sisa Penghasilan   : %s\n", formatRupiah(p.SisaGaji))
	fmt.Printf("  Batas Aman Cicilan : %s\n", formatRupiah(p.BatasCicilan))
	fmt.Printf("  Total Bunga        : %s (%.2f%%/thn, %d bln)\n", formatRupiah(p.TotalBunga), p.BungaTahunan, p.Tenor)
	fmt.Printf("  Total Bayar        : %s\n", formatRupiah(p.TotalBayar))
	fmt.Printf("  Angsuran / Bulan   : %s\n", formatRupiah(p.Angsuran))
	fmt.Printf("  Status             : %s\n", p.Status)
	fmt.Printf("  Keterangan         : %s\n", p.Alasan)
	fmt.Println("------------------------------------------------")
}

func cetakRekap(daftar []Pengajuan) {
	var layakCount int
	var totalPinjamanLayak float64

	fmt.Println("\n================================================================================")
	fmt.Println("                          REKAP HASIL SIMULASI KREDIT")
	fmt.Println("================================================================================")
	fmt.Printf("%-3s | %-18s | %-18s | %-18s | %-11s\n", "No", "Nama Nasabah", "Angsuran / Bulan", "Total Pinjaman", "Status")
	fmt.Println("--------------------------------------------------------------------------------")

	for i, p := range daftar {
		fmt.Printf("%-3d | %-18s | %-18s | %-18s | %-11s\n",
			i+1,
			potongTeks(p.Nama, 18),
			formatRupiah(p.Angsuran),
			formatRupiah(p.Pinjaman),
			p.Status,
		)
		if p.Status == "LAYAK" {
			layakCount++
			totalPinjamanLayak += p.Pinjaman
		}
	}

	tidakLayakCount := len(daftar) - layakCount
	fmt.Println("================================================================================")
	fmt.Printf("Total Pengajuan      : %d\n", len(daftar))
	fmt.Printf("Layak                : %d\n", layakCount)
	fmt.Printf("Tidak Layak          : %d\n", tidakLayakCount)
	fmt.Printf("Total Pinjaman Layak : %s\n", formatRupiah(totalPinjamanLayak))
	fmt.Println("================================================================================")
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("================================================")
	fmt.Println("     SIMULASI KELAYAKAN KREDIT & ANGSURAN")
	fmt.Println("================================================")

	jumlah := bacaIntPositif(reader, "Masukkan jumlah pengajuan: ")
	daftar := make([]Pengajuan, 0, jumlah)

	for i := 1; i <= jumlah; i++ {
		fmt.Printf("\n--- Pengajuan ke-%d dari %d ---\n", i, jumlah)

		p := Pengajuan{
			Nama:         bacaNama(reader, "Nama Nasabah               : "),
			Penghasilan:  bacaFloat(reader, "Penghasilan per bulan (Rp) : ", false),
			Pengeluaran:  bacaFloat(reader, "Pengeluaran per bulan (Rp) : ", false),
			Pinjaman:     bacaFloat(reader, "Jumlah Pinjaman (Rp)       : ", true),
			Tenor:        bacaIntPositif(reader, "Tenor (bulan)              : "),
			BungaTahunan: bacaFloat(reader, "Bunga per tahun (%)        : ", false),
		}

		hitungSimulasi(&p)
		cetakHasil(p)
		daftar = append(daftar, p)
	}

	cetakRekap(daftar)
}