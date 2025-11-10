class Coffe extends Drink {
  // Atributos privados
  #Type;       // 4to atributo privado llamado type con tipo de dato string
  #WithMilk;   // 5to atributo privado llamado withmilk con tipo de dato bool

  // Constructor
  constructor(type, price) {
    super("Café", price);

    this.#Type = type;
    // 2do atributo público llamado bean con el tipo de dato string
    this.Bean = "Arabica";
    // 3cer atributo protegido llamado roast con el tipo de dato string
    this._Roast = "Medio";
    this.#WithMilk = false; 
    // 4to atributo protegido llamado isdecaf con el tipo de dato bool
    this._IsDecaf = false;
  }

  // Métodos sin parámetros

  // 1er método Override llamado Prepare, sirve para mostrar el proceso de preparación del café según su tipo
  Prepare() { console.log(`Preparando un café tipo ${this.#Type}`); }

  // 2do método GrindBeans, sirve para indicar que se están moliendo los granos de café
  GrindBeans() { console.log("Molinedo los granos de café."); }

  // 3er método Brew, sirve para simular que el café se está preparando con agua caliente
  Brew() { console.log("Preparando el café con agua caliente."); }

  // 4to método ServeHot, sirve para indicar que el café se está sirviendo caliente
  ServeHot() { console.log("Sirviendo café caliente."); }

  // 5to método AddMilkSimple, sirve para agregar leche al café de manera directa
  AddMilkSimple() { this.#WithMilk = true; }

  // Métodos con parámetros

  // 6to método ChangeType, sirve para cambiar el tipo de café (por ejemplo de Capuchino a Expreso)
  ChangeType(newType) { this.#Type = newType; }

  // 7mo método ChangeRoast, sirve para definir el tipo de tueste del café (suave, medio o fuerte)
  ChangeRoast(roast) { this._Roast = roast; }

  // 8vo método SetDecaf, sirve para indicar si el café será descafeinado o no
  SetDecaf(decaf) { this._IsDecaf = decaf; }

  // 9no método AddMilkOption, sirve para decidir si se le agregará leche según el parámetro recibido
  AddMilkOption(addMilk) { this.#WithMilk = addMilk; }

  // 10mo método Override ShowInfo, sirve para mostrar el nombre, tipo y precio del café en pantalla
  ShowInfo() { return `${this.Name} (${this.#Type}) - Precio: $${this._Price}`; }
}
