package main

import (
	"fmt"
	"sync"
	"time"
	"weekly8/task1"
	"weekly8/task2"
	"weekly8/task3"
	"weekly8/task4"
)

func main() {
	//Task 1
	number := []int{1, 2, 3, 4, 5}
	inputNull := []int{}
	var inputNil []int
	task1.ProcessNumber(number)          //tampilkan ke layar saat input valid
	task1.ProcessNumber(inputNull)       //Input kosong, maka timbul panic dengan pesan
	err := task1.ProcessNumber(inputNil) //Input nil maka berikan error
	if err != nil {
		fmt.Println("Error : ", err)
	}

	//Task 2
	fmt.Println()
	urls := []string{
		"google.com",
		"facebook.com",
		"golang.com",
		"github.com",
		"Youtube.com",
	}

	ch := make(chan string)
	var wg sync.WaitGroup

	go func() {
		for msg := range ch {
			fmt.Println("[LOG]", msg)
		}
	}()
	for _, url := range urls {
		wg.Add(1)
		go task2.WebFetcher(url, ch, &wg)
	}

	wg.Wait()
	close(ch)

	time.Sleep(1 * time.Second)
	fmt.Println("Fetch Selesai")

	//Task 3
	fmt.Println()
	manager := task3.UserManager{
		Users: make(map[int]*task3.User),
	}
	manager.AddUser(task3.User{ID: 1, Nama: "Akmal"})
	manager.AddUser(task3.User{ID: 2, Nama: "Aqil"})
	manager.AddUser(task3.User{ID: 3, Nama: "Ali"})
	manager.AddUser(task3.User{ID: 4, Nama: "Angga"})

	errDuplicate :=
		manager.AddUser(task3.User{ID: 2, Nama: "Ilham"})
	if errDuplicate != nil {
		fmt.Println(errDuplicate)
	}
	u1, err1 := manager.GetUser(2)
	if err1 == nil {
		fmt.Printf("Ditemukan: ID=%d, Nama=%s\n", u1.ID, u1.Nama)
	} else {
		fmt.Println(err1)
	}

	u2, err2 := manager.GetUser(10)
	if err2 == nil {
		fmt.Printf("Ditemukan: ID=%d, Nama=%s\n", u2.ID, u2.Nama)
	} else {
		fmt.Println(err2)
	}

	//Task 4
	fmt.Println()
	lingkaran := task4.Circle{Radius: 7}
	persegiPanjang := task4.Rectangle{Tinggi: 10, Lebar: 5}

	daftarBentuk := []task4.Shape{lingkaran, persegiPanjang}
	totalLuas := task4.HitungTotalArea(daftarBentuk)

	fmt.Printf("Luas Lingkaran: %.2f\n", lingkaran.Area())
	fmt.Printf("Luas Persegi Panjang: %.2f\n", persegiPanjang.Area())

	fmt.Println("--------------------")
	fmt.Printf("Total Area dari semua bentuk: %2f\n", totalLuas)
}
