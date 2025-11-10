class Barista {
  // Atributos privados
  #TotalSales;  // 10mo atributo privado llamado TotalSales con el tipo de dato int
  #Salary;      // 11vo atributo privado llamado salary con el tipo de dato double

  // Constructor
  constructor(name) {
    // 6to atributo público llamado name con el tipo de dato string
    this.Name = name;

    // 8vo atributo protegido llamado IsWorking con el tipo de dato bool
    this._IsWorking = true;

    // 7mo atributo público llamado shift con el tipo de dato string
    this.Shift = "Mañana";

    this.#TotalSales = 0;
    this.#Salary = 1500;
  }

  // Métodos sin parámetros

  // 1er método ShowInfo, sirve para mostrar el nombre del barista y la cantidad total de ventas realizadas
  ShowInfo() { console.log(`Barista: ${this.Name} - Ventas totales: ${this.#TotalSales}`); }

  // 2do método StartShift, sirve para indicar que el barista ha comenzado su turno de trabajo
  StartShift() { console.log(`${this.Name} comenzó su turno.`); }

  // 3er método EndShift, sirve para indicar que el barista ha terminado su turno
  EndShift() { console.log(`${this.Name} terminó su turno.`); }

  // 4to método TakeBreak, sirve para mostrar que el barista está tomando un descanso
  TakeBreak() { console.log(`${this.Name} está tomando un descanso.`); }

  // 5to método CleanArea, sirve para mostrar que el barista está limpiando su zona de trabajo
  CleanArea() { console.log(`${this.Name} está limpiando su área de trabajo.`); }

  // Métodos con parámetros

  // 6to método PrepareDrink, sirve para simular que el barista prepara una bebida y registra la venta
  PrepareDrink(drink) {
    console.log(`${this.Name} está preparando ${drink.Name}`);
    drink.Prepare();
    this.#RegisterSale(drink);
  }

  // 7mo método RegisterSale, sirve para aumentar el número de ventas del barista y mostrar la venta registrada
  #RegisterSale(drink) {
    this.#TotalSales++;
    console.log(`Venta registrada: ${drink.Name}. Total ventas: ${this.#TotalSales}`);
  }

  // 8vo método ReceiveSalary, sirve para aumentar el salario del barista según la cantidad recibida
  ReceiveSalary(amount) { this.#Salary += amount; }

  // 9no método ChangeShift, sirve para cambiar el turno actual del barista (mañana, tarde o noche)
  ChangeShift(newShift) { this.Shift = newShift; }

  // 10mo método EvaluateDrink, sirve para que el barista dé su opinión sobre una bebida
  EvaluateDrink(feedback) { console.log(`Opinión del barista: ${feedback}`); }
}
