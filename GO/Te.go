package main

import "fmt"

// Clase Te
type Te struct {
    Drink

    // Atributos

    //8vo atributo privado llamado flavor con el tipo de dato string
    flavor string

    //6to atributo protegido llamado isherbal con el tipo de dato bool
    IsHerbal bool

    //9no atributo privado llamado OriginCountry con el tipo de dato string
    originCountry string

    //5to atributo publico llamado WithHoney con el tipo de dato bool
    WithHoney bool

    //7mo atributo protegido llamado color con el tipo de dato string
    Color string
}

// Constructor
func NewTe(flavor string, price float64) *Te {
    return &Te{
        Drink: Drink{
            Name:  "Té",
            Price: price,
        },
        flavor:        flavor,
        IsHerbal:      false,
        originCountry: "China",
        WithHoney:     false,
        Color:         "Verde",
    }
}

// Métodos GET y SET para los atributos privados
func (t *Te) GetFlavor() string {
    return t.flavor
}

func (t *Te) SetFlavor(flavor string) {
    t.flavor = flavor
}

func (t *Te) GetOriginCountry() string {
    return t.originCountry
}

func (t *Te) SetOriginCountry(originCountry string) {
    t.originCountry = originCountry
}

// Métodos sin parámetros

// 1er método Override llamado Prepare, sirve para mostrar que se está preparando un té según su sabor
func (t *Te) Prepare() {
    fmt.Println("Preparando un té con sabor", t.flavor)
}

// 2do método AddHoney, sirve para indicar que se le agregó miel al té
func (t *Te) AddHoney() {
    t.WithHoney = true
}

// 3er método BoilWater, sirve para mostrar que se está hirviendo el agua para preparar el té
func (t *Te) BoilWater() {
    fmt.Println("Hirviendo agua para el té.")
}

// 4to método Steep, sirve para indicar que la bolsita de té se está dejando reposar en el agua caliente
func (t *Te) Steep() {
    fmt.Println("Dejando reposar la bolsita de té.")
}

// 5to método ServeCold, sirve para mostrar que el té se está sirviendo frío
func (t *Te) ServeCold() {
    fmt.Println("Sirviendo té frío.")
}

// Métodos con parámetros

// 6to método ChangeFlavor, sirve para cambiar el sabor del té (por ejemplo, de verde a manzanilla)
func (t *Te) ChangeFlavor(newFlavor string) {
    t.flavor = newFlavor
}

// 7mo método SetHerbal, sirve para indicar si el té es herbal o no
func (t *Te) SetHerbal(herbal bool) {
    t.IsHerbal = herbal
}

// 8vo método SetOriginCountry, sirve para asignar el país de origen del té
func (t *Te) SetOriginCountryManual(country string) {
    t.originCountry = country
}

// 9no método ChangeColor, sirve para cambiar el color del té (por ejemplo, verde, rojo o negro)
func (t *Te) ChangeColor(color string) {
    t.Color = color
}

// 10mo método Override ShowInfo, sirve para mostrar el nombre, sabor y precio del té en pantalla
func (t *Te) ShowInfo() string {
    return fmt.Sprintf("%s (%s) - Precio: $%.2f", t.Name, t.flavor, t.Price)
}
