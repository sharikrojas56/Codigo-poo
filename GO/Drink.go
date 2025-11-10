package main

import "fmt"

// Clase abstracta Drink
type Drink struct {
    // Atributos

    // 1er atributo publico llamado name con el tipo de dato string
    Name string

    // 1er atributo protegido llamado price con el tipo de dato double
    Price float64

    //1er atributo privado llamado size con el tipo de dato int
    size int

    //2do atributo privado llamado temperature con el tipo de dato string
    temperature string

    //2do atributo protegido llamado origin con el tipo de dato string
    Origin string

    // 3cer atributo privado llamado HasSugar con el tipo de dato bool
    hasSugar bool
}

// Métodos GET y SET para los atributos privados
func (d *Drink) GetSize() int {
    return d.size
}

func (d *Drink) SetSize(size int) {
    d.size = size
}

func (d *Drink) GetTemperature() string {
    return d.temperature
}

func (d *Drink) SetTemperature(temp string) {
    d.temperature = temp
}

func (d *Drink) GetHasSugar() bool {
    return d.hasSugar
}

func (d *Drink) SetHasSugar(hasSugar bool) {
    d.hasSugar = hasSugar
}

// Métodos sin parámetros



// 2do método AddSugar, sirve para agregar azúcar a la bebida
func (d *Drink) AddSugar() {
    d.hasSugar = true
}

// 3er método RemoveSugar, sirve para quitar el azúcar de la bebida
func (d *Drink) RemoveSugar() {
    d.hasSugar = false
}

// 4to método mix, sirve para mostrar que se está mezclando la bebida
func (d *Drink) Mix() {
    fmt.Println("Mezclando la bebida.")
}

// 5to método Serve, sirve para mostrar que la bebida está siendo servida
func (d *Drink) Serve() {
    fmt.Println("Sirviendo", d.Name)
}

// Métodos con parámetros

// 6to método SetTemperature, sirve para establecer la temperatura de la bebida
func (d *Drink) SetTemperature(temp string) {
    d.temperature = temp
}

// 7mo método SetSize, sirve para definir el tamaño de la bebida en mililitros
func (d *Drink) SetSizeManual(size int) {
    d.size = size
}

// 8vo método SetOrigin, sirve para asignar el país o lugar de origen de la bebida
func (d *Drink) SetOrigin(origin string) {
    d.Origin = origin
}

// 9no método ShowInfo, sirve para mostrar el nombre y precio de la bebida
func (d *Drink) ShowInfo() string {
    return fmt.Sprintf("%s - Precio: $%.2f", d.Name, d.Price)
}

// 10mo método Rename, sirve para cambiar el nombre de la bebida
func (d *Drink) Rename(newName string) {
    d.Name = newName
}
