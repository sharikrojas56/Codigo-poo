// Clase base abstracta Drink
class Drink {
  // Atributos privados
  #Size;          // 1er atributo privado llamado size con el tipo de dato int
  #Temperature;   // 2do atributo privado llamado temperature con el tipo de dato string
  #HasSugar;      // 3cer atributo privado llamado HasSugar con el tipo de dato bool

  // Constructor
  constructor(name, price) {
    // 1er atributo público llamado name con el tipo de dato string
    this.Name = name;

    // 1er atributo protegido llamado price con el tipo de dato double
    this._Price = price;

    // 2do atributo protegido llamado origin con el tipo de dato string
    this._Origin = "";

    // Inicialización de atributos privados
    this.#Size = 0;
    this.#Temperature = "";
    this.#HasSugar = false;
  }

  // Métodos sin parámetros

  // 1er método abstracto llamado Prepare, sirve para indicar que cada bebida debe definir cómo se prepara
  Prepare() { 
    throw new Error("El método 'Prepare' debe ser implementado en la subclase.");
  }

  // 2do método AddSugar, sirve para agregar azúcar a la bebida
  AddSugar() { this.#HasSugar = true; }

  // 3er método RemoveSugar, sirve para quitar el azúcar de la bebida
  RemoveSugar() { this.#HasSugar = false; }

  // 4to método mix, sirve para mostrar que se está mezclando la bebida
  Mix() { console.log("Mezclando la bebida."); }

  // 5to método Serve, sirve para mostrar que la bebida está siendo servida
  Serve() { console.log(`Sirviendo ${this.Name}.`); }

  // Métodos con parámetros

  // 6to método SetTemperature, sirve para establecer la temperatura de la bebida
  SetTemperature(temp) { this.#Temperature = temp; }

  // 7mo método SetSize, sirve para definir el tamaño de la bebida en mililitros
  SetSize(size) { this.#Size = size; }

  // 8vo método SetOrigin, sirve para asignar el país o lugar de origen de la bebida
  SetOrigin(origin) { this._Origin = origin; }

  // 9no método ShowInfo, sirve para mostrar el nombre y precio de la bebida
  ShowInfo() { return `${this.Name} - Precio: $${this._Price}`; }

  // 10mo método Rename, sirve para cambiar el nombre de la bebida
  Rename(newName) { this.Name = newName; }
}
