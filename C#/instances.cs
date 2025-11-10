using System;

public class Instances
{
    public static void Main()
    {
        Coffe coffee = new Coffe("Capuchino", 5.0);
        Te tea = new Te("Verde", 3.5);
        Barista barista = new Barista("Juan");
        Customer customer = new Customer("Ana", 20);

        barista.PrepareDrink(coffee);
        customer.BuyDrink(coffee);
        customer.ShowInfo();

        barista.PrepareDrink(tea);
        customer.BuyDrink(tea);
        customer.ShowInfo();

        barista.ShowInfo();

        // Polimorfismo
        Drink drink = coffee;
        drink.Prepare();
        drink = tea;
        drink.Prepare();

        Console.WriteLine("fin");
    }
}
