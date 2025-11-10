using System;

public class Customer
{
    // Atributos

    //3cer atributo publico llamado name con el tipo de dato string
    public string Name { get; set; }

    // 6to atributo privado llamado money con el tipo de dato double
    private double Money { get; set; }

    //  5to atributo protegido llamado PurchasedDrink es de tipo Drink o sea, puede guardar cualquier bebida
    protected Drink PurchasedDrink { get; set; }

    //7mo atributo privado llamado DrinksBought del tipo de dato int
    private int DrinksBought { get; set; }

    // 4to atributo publico llamado ismember del tipo de dato bool
    public bool IsMember { get; set; }

    // Constructor
    public Customer(string name, double money)
    {
        Name = name;
        Money = money;
        DrinksBought = 0;
        IsMember = false;
    }

    // Métodos sin parámetros

    // 1er método ShowInfo, sirve para mostrar el nombre del cliente, su dinero y la bebida que compró
    public void ShowInfo()
    {
        Console.WriteLine($"Cliente: {Name} - Dinero: ${Money}");
        Console.WriteLine($"Bebida comprada: {PurchasedDrink.ShowInfo()}");
    }

    // 2do método BecomeMember, sirve para convertir al cliente en miembro del local
    public void BecomeMember() => IsMember = true;

    // 3er método Greet, sirve para mostrar un saludo del cliente por consola
    public void Greet() => Console.WriteLine($"Hola, soy {Name}!");

    // 4to método RequestMenu, sirve para simular que el cliente pide ver el menú de bebidas
    public void RequestMenu() => Console.WriteLine("Mostrando menú de bebidas.");

    // 5to método LeaveShop, sirve para indicar que el cliente salió de la tienda
    public void LeaveShop() => Console.WriteLine($"{Name} se fue de la tienda.");


    // Métodos con parámetros

    // 6to método AddMoney, sirve para aumentar el dinero del cliente según el valor recibido
    public void AddMoney(double amount) => Money += amount;

    // 7mo método SpendMoney, sirve para reducir el dinero del cliente al gastar una cantidad
    public void SpendMoney(double amount) => Money -= amount;

    // 8vo método BuyDrink, sirve para registrar la bebida que el cliente compró
    public void BuyDrink(Drink drink)
    {
        PurchasedDrink = drink;
        DrinksBought++;
        Console.WriteLine($"{Name} compró {drink.Name}");
    }

    // 9no método RecommendDrink, sirve para mostrar un mensaje donde el cliente recomienda una bebida
    public void RecommendDrink(string drink) => Console.WriteLine($"{Name} recomienda {drink}");

    // 10mo método RateDrink, sirve para que el cliente califique la bebida con estrellas
    public void RateDrink(int stars) => Console.WriteLine($"{Name} calificó la bebida con {stars} estrellas.");

}