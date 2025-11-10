class Te extends Drink {
  // Atributos privados
  #Flavor;          // 8vo atributo privado llamado flavor con el tipo de dato string
  #OriginCountry;   // 9no atributo privado llamado OriginCountry con el tipo de dato string

  // Constructor
  constructor(flavor, price) {
    super("Té", price);

    this.#Flavor = flavor;
    // 6to atributo protegido llamado isherbal con el tipo de dato bool
    this._IsHerbal = false;
    this.#OriginCountry = "China";
    // 5to atributo público llamado WithHoney con el tipo de dato bool
    this.WithHoney = false;
    // 7mo atributo protegido llamado color con el tipo de dato string
    this._Color = "Verde";
  }

  // Métodos sin parámetros

  // 1er método Override llamado Prepare, sirve para mostrar que se está preparando un té según su sabor
  Prepare() { console.log(`Preparando un té con sabor ${this.#Flavor}`); }

  // 2do método AddHoney, sirve para indicar que se le agregó miel al té
  AddHoney() { this.WithHoney = true; }

  // 3er método BoilWater, sirve para mostrar que se está hirviendo el agua para preparar el té
  BoilWater() { console.log("Hirviendo agua para el té."); }

  // 4to método Steep, sirve para indicar que la bolsita de té se está dejando reposar en el agua caliente
  Steep() { console.log("Dejando reposar la bolsita de té."); }

  // 5to método ServeCold, sirve para mostrar que el té se está sirviendo frío
  ServeCold() { console.log("Sirviendo té frío."); }

  // Métodos con parámetros

  // 6to método ChangeFlavor, sirve para cambiar el sabor del té (por ejemplo, de verde a manzanilla)
  ChangeFlavor(newFlavor) { this.#Flavor = newFlavor; }

  // 7mo método SetHerbal, sirve para indicar si el té es herbal o no
  SetHerbal(herbal) { this._IsHerbal = herbal; }

  // 8vo método SetOriginCountry, sirve para asignar el país de origen del té
  SetOriginCountry(country) { this.#OriginCountry = country; }

  // 9no método ChangeColor, sirve para cambiar el color del té (por ejemplo, verde, rojo o negro)
  ChangeColor(color) { this._Color = color; }

  // 10mo método Override ShowInfo, sirve para mostrar el nombre, sabor y precio del té en pantalla
  ShowInfo() { return `${this.Name} (${this.#Flavor}) - Precio: $${this._Price}`; }
}
