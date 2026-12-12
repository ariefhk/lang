package main

import "fmt"

/**
 * ==================================================
 * 1. Hello World — Latihan
 * Mencetak perkenalan diri dengan parameter nama.
 * ==================================================
 */
func latihanHelloWorld(name string){
  fmt.Println("Nama saya: ", name)
  fmt.Println("Saya sedang belajar bahasa pemrograman Go")
  fmt.Println("Hari ke-1")
}

/**
 * ==================================================
 * 1. Hello World — Materi
 * Program Go pertama: mencetak teks ke terminal.
 * ==================================================
 */
func helloWorld(){
  fmt.Println("Hello World")
}

/**
 * ==================================================
 * 2. Variabel, Tipe Data, Konstanta — Latihan
 * ==================================================
 */
func latihanVariableAndDataType(){}

/**
 * ==================================================
 * 2. Variabel, Tipe Data, Konstanta — Materi
 * var, type inference, short declaration (:=), const.
 * ==================================================
 */
func variableAndDataType(){
  var name string = "Arief"
  var umur int = 25
  var domisili = "Bandung" // type inference | go menebakkan tipe data secara otomatis

  hobi:= "Membuat program" // short declaration | hanya bisa digunakan di dalam function

  const pi float64 = 3.14 // constant | tidak bisa diubah nilainya

  fmt.Println("Nama saya: ", name)
  fmt.Println("Umur saya: ", umur)
  fmt.Println("Domisili saya: ", domisili)
  fmt.Println("Hobi saya: ", hobi)
  fmt.Println("Nilai pi: ", pi)
}

/**
 * ==================================================
 * 3. Percabangan & Perulangan — Latihan
 * ==================================================
 */
func latihanPercabanganDanPerulangan(){}

/**
 * ==================================================
 * 3. Percabangan & Perulangan — Materi
 * if, switch, for.
 * ==================================================
 */
func percabanganDanPerulangan(){
  nilai := 80

  // percabangan if-else
  if nilai >= 80{
    fmt.Println("Nilai A")
  }else if nilai >= 70{
    fmt.Println("Nilai B")
  }else if nilai >= 60{
    fmt.Println("Nilai C")
  }else{
    fmt.Println("Nilai D")
  }

  umur := 20
  punyaKTP := true

  // percabangan if dengan multiple condition
  if umur >= 17 && punyaKTP{
    fmt.Println("Boleh membuat SIM")
  }

  // percabangan switch
  if sisa := 10%3; sisa == 0{
    fmt.Println("Sisa bagi 10 dengan 3 adalah 0")
  }else{
    fmt.Println("Sisa bagi 10 dengan 3 adalah ", sisa)
  }

  nilai = 90 // redeclare nilai untuk switch
  
  // switch dengan multiple case
  switch nilai{
  case 80, 90, 100:
    fmt.Println("Nilai A")
  case 70, 75:
    fmt.Println("Nilai B")
  default:
    fmt.Println("Nilai C")
  }

  // perulangan for
  for i :=0; i< 5;i++{
    fmt.Println("Perulangan ke-", i)
  }

  // perulangan dengan while-like
  j := 0
  for j< 5{
    fmt.Println("Perulangan ke-", j)
    j++
  }

  // perulangan tanpa kondisi (infinite loop)
  // for{
  //   fmt.Println("Perulangan tanpa kondisi")
  // }

  // range dengan angka
  for i := range 5{
    fmt.Println("Perulangan ke-", i)
  }

  // break dan continue
  for i := 0; i<10;i++{
    if i % 2==0{
      fmt.Println("Continue di i =", i)
      continue
    }

    if i == 7{
      fmt.Println("Break di i =", i)
      break
    }

    fmt.Println("Perulangan ke-", i)
  }
}

/**
 * ==================================================
 * 4. Function & Multiple Return Value — Latihan
 * ==================================================
 */
func latihanFunctionAndMultipleReturnValue(){}

/**
 * ==================================================
 * 4. Function & Multiple Return Value — Materi
 * ==================================================
 */

func sapa(nama string){
  fmt.Println("Halo, ", nama)
}

func tambah(a int, b int) int{
  return a + b
}

func bagiDanSisa(a int, b int) (int, int){
  hasilBagi := a / b
  sisaBagi := a % b

  return hasilBagi, sisaBagi
}

func namedReturnValue(a int, b int) (hasilBagi int, sisaBagi int){
  hasilBagi = a / b
  sisaBagi = a % b

  return
}

func variadicFunction(numbers ...int) (int){
  total := 0
  for _, number := range numbers{
    total += number
  }
  return total
}

func closureFunction() func() int{
  hitung := 0

  return func() int{
    hitung++
    return hitung
  }
}


func functionAndMultipleReturnValue(){

  // function dengan parameter
  sapa("Fauzan")

  // function dengan return value
  hasil := tambah(10, 20)
  fmt.Println("Hasil penjumlahan: ", hasil)

  // function dengan multiple return value
  hasilBagi, sisaBagi := bagiDanSisa(10, 3)
  fmt.Println("Hasil bagi: ", hasilBagi)
  fmt.Println("Sisa bagi: ", sisaBagi)

  // function dengan named return value
  namedHasilBagi, namedSisaBagi := namedReturnValue(10, 3)
  fmt.Println("Hasil bagi (named): ", namedHasilBagi)
  fmt.Println("Sisa bagi (named): ", namedSisaBagi)

  // function dengan variadic parameter
  total := variadicFunction(1, 2, 3, 4, 5)
  fmt.Println("Total: ", total)

  // anonymous function
  anonoymousFunction := func(a int, b int) int{
    return a + b  
  }
  fmt.Println("Total: ", anonoymousFunction(10, 20))

  // closure function
  closure := closureFunction()
  fmt.Println("Closure 1: ", closure())
  fmt.Println("Closure 2: ", closure())
  fmt.Println("Closure 3: ", closure())

  // defer function
  defer fmt.Println("Selesai!")
  fmt.Println("Mulai")
  fmt.Println("Proses")


}

/**
 * ==================================================
 * 5. Array, Slice, Map — Latihan
 * ==================================================
 */
func latihanArraySliceMap(){}

/**
 * ==================================================
 * 5. Array, Slice, Map — Materi
 * ==================================================
 */
func arraySliceMap(){}

/**
 * ==================================================
 * 6. Struct & Method — Latihan
 * ==================================================
 */
func latihanStructAndMethod(){}

/**
 * ==================================================
 * 6. Struct & Method — Materi
 * ==================================================
 */
func structAndMethod(){}

/**
 * ==================================================
 * 7. Pointer — Latihan
 * ==================================================
 */
func latihanPointers(){}

/**
 * ==================================================
 * 7. Pointer — Materi
 * ==================================================
 */
func pointers(){}

/**
 * ==================================================
 * 8. Interface — Latihan
 * ==================================================
 */
func latihanInterfaces(){}

/**
 * ==================================================
 * 8. Interface — Materi
 * ==================================================
 */
func interfaces(){}

/**
 * ==================================================
 * 9. Error Handling — Latihan
 * ==================================================
 */
func latihanErrorHandling(){}

/**
 * ==================================================
 * 9. Error Handling — Materi
 * ==================================================
 */
func errorHandling(){}

/**
 * ==================================================
 * 10. Package & Module — Latihan
 * ==================================================
 */
func latihanPackageAndModule(){}

/**
 * ==================================================
 * 10. Package & Module — Materi
 * ==================================================
 */
func packageAndModule(){}

/**
 * ==================================================
 * 11. Goroutine & Channel — Latihan
 * ==================================================
 */
func latihanGoroutineAndChannel(){}

/**
 * ==================================================
 * 11. Goroutine & Channel — Materi
 * ==================================================
 */
func goroutineAndChannel(){}

/**
 * ==================================================
 * 12. Testing — Latihan
 * ==================================================
 */
func latihanTesting(){}

/**
 * ==================================================
 * 12. Testing — Materi
 * ==================================================
 */
func testing(){}

/**
 * ==================================================
 * 13. Project Kecil: CLI App
 * ==================================================
 */
func projectKecilCLIApp(){}

/**
 * ==================================================
 * 14. Project: REST API Sederhana
 * ==================================================
 */
func projectRESTAPIsederhana(){}

/**
 * ==================================================
 * MAIN — Entry point
 * Menjalankan semua materi & latihan secara berurutan.
 * ==================================================
 */
func main(){

  // 1. Hello World
  helloWorld()
  latihanHelloWorld("Fauzan")
  // 2. Variabel, tipe data, konstanta
  variableAndDataType()
  latihanVariableAndDataType()
  // 3. Percabangan & perulangan (if, switch, for)
  percabanganDanPerulangan()
  // 4. Function & multiple return value
  functionAndMultipleReturnValue()
  // 5. Array, slice, map
  arraySliceMap()
  // 6. Struct & method
  structAndMethod()
  // 7. Pointer
  pointers()
  // 8. Interface
  interfaces()
  // 9. Error handling
  errorHandling()
  // 10. Package & module
  packageAndModule()
  // 11. Goroutine & channel
  goroutineAndChannel()
  // 12. Testing
  testing()
  // 13. Project kecil: CLI app
  projectKecilCLIApp()
  // 14. Project: REST API sederhana
  projectRESTAPIsederhana()

}
