class Customer {
  // Atributos privados
  #Money;         // 6to atributo privado llamado money con el tipo de dato double
  #DrinksBought;  // 7mo atributo privado llamado DrinksBought con el tipo de dato int

  // Constructor
  constructor(name, money) {
    // 3cer atributo público llamado name con el tipo de dato string
    this.Name = name;

    this.#Money = money;
    this.#DrinksBought = 0;

    // 4to atributo público llamado IsMember del tipo de dato bool
    this.IsMember = false;

    // 5to atributo protegido llamado PurchasedDrink es de tipo Drink
    this._PurchasedDrink = null;
  }

  // Métodos sin parámetros

  // 1er método ShowInfo, sirve para mostrar el nombre del cliente, su dinero y la bebida que compró
  ShowInfo() {
    console.log(`Cliente: ${this.Name} - Dinero: $${this.#Money}`);
    
  }

  // 2do método BecomeMember, sirve para convertir al cliente en miembro del local
  BecomeMember() { this.IsMember = true; }

  // 3er método Greet, sirve para mostrar un saludo del cliente por consola
  Greet() { console.log(`Hola, soy ${this.Name}!`); }

  // 4to método RequestMenu, sirve para simular que el cliente pide ver el menú de bebidas
  RequestMenu() { console.log("Mostrando menú de bebidas."); }

  // 5to método LeaveShop, sirve para indicar que el cliente salió de la tienda
  LeaveShop() { console.log(`${this.Name} se fue de la tienda.`); }

  // Métodos con parámetros

  // 6to método AddMoney, sirve para aumentar el dinero del cliente según el valor recibido
  AddMoney(amount) { this.#Money += amount; }

  // 7mo método SpendMoney, sirve para reducir el dinero del cliente al gastar una cantidad
  SpendMoney(amount) { this.#Money -= amount; }

  // 8vo método BuyDrink, sirve para registrar la bebida que el cliente compró
  BuyDrink(drink) {
    this._PurchasedDrink = drink;
    this.#DrinksBought++;
    console.log(`${this.Name} compró ${drink.Name}`);
  }

  // 9no método RecommendDrink, sirve para mostrar un mensaje donde el cliente recomienda una bebida
  RecommendDrink(drink) { console.log(`${this.Name} recomienda ${drink}`); }

  // 10mo método RateDrink, sirve para que el cliente califique la bebida con estrellas
  RateDrink(stars) { console.log(`${this.Name} calificó la bebida con ${stars} estrellas.`); }
}
