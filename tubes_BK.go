package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Product struct {
	Nama  string
	Stok  int
	Harga int
}

type ItemBeli struct {
	Nama     string
	Jumlah   int
	Subtotal int
}

func ProdukTersedia(stok int) bool {
	return stok > 0
}

func CariProdukByNama(products []Product, nama string) *Product {
	for i := range products {
		if strings.EqualFold(products[i].Nama, nama) {
			return &products[i]
		}
	}
	return nil
}

func TampilkanProduk(products []Product) {
	fmt.Println("Daftar Produk Sekarang")
	for _, p := range products {
		status := "Habis"
		if ProdukTersedia(p.Stok) {
			status = "Tersedia"
		}
		fmt.Printf("Nama: %s | Stok: %d | Status: %s\n", p.Nama, p.Stok, status)
	}
	fmt.Println()
}

func mainmenu() {
	reader := bufio.NewReader(os.Stdin)

	products := []Product{
		{Nama: "Laptop Pro X", Stok: 5, Harga: 15000000},
		{Nama: "Smartphone Z10", Stok: 0, Harga: 4500000},
		{Nama: "Headset Gaming Vortex", Stok: 12, Harga: 75000},
		{Nama: "Mouse Wireless", Stok: 8, Harga: 105000},
	}

	var totalSemua int
	var keranjang []ItemBeli

	fmt.Println("Selamat Datang di Toko Elektronik")
	TampilkanProduk(products)

	for {
		fmt.Print("Masukkan nama produk yang ingin dibeli (ketik 'selesai' untuk keluar): ")
		inputNama, _ := reader.ReadString('\n')
		inputNama = strings.TrimSpace(inputNama)

		if strings.EqualFold(inputNama, "selesai") {
			break
		}

		produk := CariProdukByNama(products, inputNama)

		if produk == nil {
			fmt.Println("Produk tidak ditemukan")
			continue
		}

		if !ProdukTersedia(produk.Stok) {
			fmt.Println("Produk habis")
			continue
		}

		var jumlah int
		fmt.Printf("Masukkan jumlah (stok tersedia %d): ", produk.Stok)
		fmt.Scanln(&jumlah)

		if jumlah <= 0 {
			fmt.Println("Jumlah tidak valid")
			continue
		}

		if jumlah > produk.Stok {
			fmt.Println("Stok tidak mencukupi")
			continue
		}

		produk.Stok -= jumlah
		subtotal := jumlah * produk.Harga
		totalSemua += subtotal

		keranjang = append(keranjang, ItemBeli{
			Nama:     produk.Nama,
			Jumlah:   jumlah,
			Subtotal: subtotal,
		})

		fmt.Println("Produk berhasil ditambahkan ke keranjang")
		fmt.Println()
	}

	fmt.Println("Rincian Produk yang Dibeli:")
	for _, item := range keranjang {
		fmt.Printf("Nama: %s | Jumlah: %d | Subtotal: %d\n",
			item.Nama, item.Jumlah, item.Subtotal)
	}

	fmt.Println()
	fmt.Println("Total Harga Belanja:", totalSemua)
	fmt.Println()

	fmt.Println("Stok Produk Setelah Pembelian:")
	TampilkanProduk(products)
}

func main() {
	mainmenu()
}
