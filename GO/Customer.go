package main

import "fmt"

// Clase Customer
type Customer struct {
    // Atributos

    //3cer atributo publico llamado name con el tipo de dato string
    Name string

    // 6to atributo privado llamado money con el tipo de dato double
    money float64

    //  5to atributo protegido llamado PurchasedDrink es de tipo Drink o sea, puede guardar cualquier bebida
    PurchasedDrink *Drink

    //7mo atributo privado llamado DrinksBought del tipo de dato int
    drinksBought int

    // 4to atributo publico llamado isMember del tipo de dato bool
    IsMember bool
}

// Constructor
func NewCustomer(name string, money float64) *Customer {
    return &Customer{
        Name:          name,
        money:         money,
        drinksBought:  0,
        IsMember:      false,
        PurchasedDrink: nil,
    }
}

// Métodos GET y SET para los atributos privados
func (c *Customer) GetMoney() float64 {
    return c.money
}

func (c *Customer) SetMoney(money float64) {
    c.money = money
}

func (c *Customer) GetDrinksBought() int {
    return c.drinksBought
}

func (c *Customer) SetDrinksBought(drinksBought int) {
    c.drinksBought = drinksBought
}

// Métodos sin parámetros

// 1er método ShowInfo, sirve para mostrar el nombre del cliente, su dinero y la bebida que compró
func (c *Customer) ShowInfo() {
    fmt.Printf("Cliente: %s - Dinero: $%.2f\n", c.Name, c.money)
    
}

// 2do método BecomeMember, sirve para convertir al cliente en miembro del local
func (c *Customer) BecomeMember() {
    c.IsMember = true
}

// 3er método Greet, sirve para mostrar un saludo del cliente por consola
func (c *Customer) Greet() {
    fmt.Println("Hola, soy", c.Name+"!")
}

// 4to método RequestMenu, sirve para simular que el cliente pide ver el menú de bebidas
func (c *Customer) RequestMenu() {
    fmt.Println("Mostrando menú de bebidas.")
}

// 5to método LeaveShop, sirve para indicar que el cliente salió de la tienda
func (c *Customer) LeaveShop() {
    fmt.Println(c.Name, "se fue de la tienda.")
}

// Métodos con parámetros

// 6to método AddMoney, sirve para aumentar el dinero del cliente según el valor recibido
func (c *Customer) AddMoney(amount float64) {
    c.money += amount
}

// 7mo método SpendMoney, sirve para reducir el dinero del cliente al gastar una cantidad
func (c *Customer) SpendMoney(amount float64) {
    c.money -= amount
}

// 8vo método BuyDrink, sirve para registrar la bebida que el cliente compró
func (c *Customer) BuyDrink(drink *Drink) {
    c.PurchasedDrink = drink
    c.drinksBought++
    fmt.Println(c.Name, "compró", drink.Name)
}

// 9no método RecommendDrink, sirve para mostrar un mensaje donde el cliente recomienda una bebida
func (c *Customer) RecommendDrink(drink string) {
    fmt.Println(c.Name, "recomienda", drink)
}

// 10mo método RateDrink, sirve para que el cliente califique la bebida con estrellas
func (c *Customer) RateDrink(stars int) {
    fmt.Printf("%s calificó la bebida con %d estrellas.\n", c.Name, stars)
}
