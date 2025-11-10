package main

import "fmt"

// Clase Coffe
type Coffe struct {
    Drink

    // Atributos

    //4to atributo privado llamado type con tipo de dato string
    typeCoffe string

    //2do atributo publico llamado bean con el tipo de dato string
    Bean string

    //3cer atributo protegido llamado roast con el tipo de dato string
    Roast string

    //5to atributo privado llamado withmilk con el tipo de dato bool
    withMilk bool

    //4to atributo protegido llamado isdecaf con el tipo de dato bool
    IsDecaf bool
}

// Constructor
func NewCoffe(typeCoffe string, price float64) *Coffe {
    return &Coffe{
        Drink: Drink{
            Name:  "Café",
            Price: price,
        },
        typeCoffe: typeCoffe,
        Bean:       "Arabica",
        Roast:      "Medio",
        withMilk:   false,
        IsDecaf:    false,
    }
}

// Métodos GET y SET para los atributos privados
func (c *Coffe) GetType() string {
    return c.typeCoffe
}

func (c *Coffe) SetType(typeCoffe string) {
    c.typeCoffe = typeCoffe
}

func (c *Coffe) GetWithMilk() bool {
    return c.withMilk
}

func (c *Coffe) SetWithMilk(withMilk bool) {
    c.withMilk = withMilk
}

// Métodos sin parámetros

// 1er método Override llamado Prepare, sirve para mostrar el proceso de preparación del café según su tipo
func (c *Coffe) Prepare() {
    fmt.Println("Preparando un café tipo", c.typeCoffe)
}

// 2do método GrindBeans, sirve para indicar que se están moliendo los granos de café
func (c *Coffe) GrindBeans() {
    fmt.Println("Moliendo los granos de café.")
}

// 3er método Brew, sirve para simular que el café se está preparando con agua caliente
func (c *Coffe) Brew() {
    fmt.Println("Preparando el café con agua caliente.")
}

// 4to método ServeHot, sirve para indicar que el café se está sirviendo caliente
func (c *Coffe) ServeHot() {
    fmt.Println("Sirviendo café caliente.")
}

// 5to método AddMilkSimple, sirve para agregar leche al café de manera directa
func (c *Coffe) AddMilkSimple() {
    c.withMilk = true
}

// Métodos con parámetros

// 6to método ChangeType, sirve para cambiar el tipo de café (por ejemplo de Capuchino a Expreso)
func (c *Coffe) ChangeType(newType string) {
    c.typeCoffe = newType
}

// 7mo método ChangeRoast, sirve para definir el tipo de tueste del café (suave, medio o fuerte)
func (c *Coffe) ChangeRoast(roast string) {
    c.Roast = roast
}

// 8vo método SetDecaf, sirve para indicar si el café será descafeinado o no
func (c *Coffe) SetDecaf(decaf bool) {
    c.IsDecaf = decaf
}

// 9no método AddMilkOption, sirve para decidir si se le agregará leche según el parámetro recibido
func (c *Coffe) AddMilkOption(addMilk bool) {
    c.withMilk = addMilk
}

// 10mo método Override ShowInfo, sirve para mostrar el nombre, tipo y precio del café en pantalla
func (c *Coffe) ShowInfo() string {
    return fmt.Sprintf("%s (%s) - Precio: $%.2f", c.Name, c.typeCoffe, c.Price)
}
