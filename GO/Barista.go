package main

import "fmt"

// Clase Barista
type Barista struct {
    // Atributos

    // 6to atributo publico llamado name con el tipo dto string
    Name string

    //10mo atributo privado llamado TotalSales con el tipo de dato int
    totalSales int

    //8vo atributo protegido llamado IsWorking  con el tipo de dato bool
    IsWorking bool

    //11vo atributo privado llamado salary con el tipo de dato double
    salary float64

    //7mo atributo publico llamado shift con el tipo de dato string
    Shift string
}

// Constructor
func NewBarista(name string) *Barista {
    return &Barista{
        Name:       name,
        totalSales: 0,
        IsWorking:  true,
        salary:     1500,
        Shift:      "Mañana",
    }
}

// Métodos GET y SET para los atributos privados
func (b *Barista) GetTotalSales() int {
    return b.totalSales
}

func (b *Barista) SetTotalSales(totalSales int) {
    b.totalSales = totalSales
}

func (b *Barista) GetSalary() float64 {
    return b.salary
}

func (b *Barista) SetSalary(salary float64) {
    b.salary = salary
}

// Métodos sin parámetros

// 1er método ShowInfo, sirve para mostrar el nombre del barista y la cantidad total de ventas realizadas
func (b *Barista) ShowInfo() {
    fmt.Printf("Barista: %s - Ventas totales: %d\n", b.Name, b.totalSales)
}

// 2do método StartShift, sirve para indicar que el barista ha comenzado su turno de trabajo
func (b *Barista) StartShift() {
    fmt.Println(b.Name, "comenzó su turno.")
}

// 3er método EndShift, sirve para indicar que el barista ha terminado su turno
func (b *Barista) EndShift() {
    fmt.Println(b.Name, "terminó su turno.")
}

// 4to método TakeBreak, sirve para mostrar que el barista está tomando un descanso
func (b *Barista) TakeBreak() {
    fmt.Println(b.Name, "está tomando un descanso.")
}

// 5to método CleanArea, sirve para mostrar que el barista está limpiando su zona de trabajo
func (b *Barista) CleanArea() {
    fmt.Println(b.Name, "está limpiando su área de trabajo.")
}

// Métodos con parámetros

// 6to método PrepareDrink, sirve para simular que el barista prepara una bebida y registra la venta
func (b *Barista) PrepareDrink(drink *Drink) {
    fmt.Println(b.Name, "está preparando", drink.Name)
    drink.Mix()
    b.registerSale(drink)
}

// 7mo método RegisterSale, sirve para aumentar el número de ventas del barista y mostrar la venta registrada
func (b *Barista) registerSale(drink *Drink) {
    b.totalSales++
    fmt.Printf("Venta registrada: %s. Total ventas: %d\n", drink.Name, b.totalSales)
}

// 8vo método ReceiveSalary, sirve para aumentar el salario del barista según la cantidad recibida
func (b *Barista) ReceiveSalary(amount float64) {
    b.salary += amount
}

// 9no método ChangeShift, sirve para cambiar el turno actual del barista (mañana, tarde o noche)
func (b *Barista) ChangeShift(newShift string) {
    b.Shift = newShift
}

// 10mo método EvaluateDrink, sirve para que el barista dé su opinión sobre una bebida
func (b *Barista) EvaluateDrink(feedback string) {
    fmt.Println("Opinión del barista:", feedback)
}
