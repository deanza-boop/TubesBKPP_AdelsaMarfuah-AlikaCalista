package main

import "fmt"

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
}

func main() {
	var jumlah, layakCount int

	fmt.Println("=== SIMULASI KELAYAKAN KREDIT & ANGSURAN ===")
	fmt.Print("Masukkan jumlah pengajuan: ")
	fmt.Scan(&jumlah)

	for i := 1; i <= jumlah; i++ {
		var p Pengajuan
		fmt.Printf("\n--- Pengajuan ke-%d ---\n", i)
		fmt.Print("Nama Nasabah (1 kata): ")
		fmt.Scan(&p.Nama)
		fmt.Print("Penghasilan per bulan (Rp): ")
		fmt.Scan(&p.Penghasilan)
		fmt.Print("Pengeluaran per bulan (Rp): ")
		fmt.Scan(&p.Pengeluaran)
		fmt.Print("Jumlah Pinjaman (Rp): ")
		fmt.Scan(&p.Pinjaman)
		fmt.Print("Tenor (bulan): ")
		fmt.Scan(&p.Tenor)
		fmt.Print("Simulasi Bunga per tahun (%): ")
		fmt.Scan(&p.BungaTahunan)

		// Perhitungan simulasi kredit
		p.SisaGaji = p.Penghasilan - p.Pengeluaran
		p.BatasCicilan = p.SisaGaji * 0.30
		p.TotalBunga = p.Pinjaman * (p.BungaTahunan / 100.0) * (float64(p.Tenor) / 12.0)
		p.TotalBayar = p.Pinjaman + p.TotalBunga
		p.Angsuran = p.TotalBayar / float64(p.Tenor)

		// Penentuan kelayakan kredit
		if p.SisaGaji > 0 && p.Angsuran <= p.BatasCicilan {
			p.Status = "LAYAK"
			layakCount++
		} else {
			p.Status = "TIDAK LAYAK"
		}

		// Output hasil per nasabah
		fmt.Printf("Hasil -> %s\n", p.Nama)
		fmt.Printf("  Sisa Penghasilan   : Rp %.2f\n", p.SisaGaji)
		fmt.Printf("  Batas Aman Cicilan : Rp %.2f\n", p.BatasCicilan)
		fmt.Printf("  Total Bunga        : Rp %.2f\n", p.TotalBunga)
		fmt.Printf("  Angsuran / Bulan   : Rp %.2f\n", p.Angsuran)
		fmt.Printf("  Status             : %s\n", p.Status)
	}

	fmt.Printf("\nTotal Pengajuan: %d | Layak: %d\n", jumlah, layakCount)
}
