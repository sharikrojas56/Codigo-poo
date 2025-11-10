using System;

public class Barista
{
    // Atributos

    // 6to atributo publico llamado name con el tipo dto string
    public string Name { get; set; }

    //10mo atributo privado llamado TotalSales con el tipo de dato int
    private int TotalSales { get; set; }

    //8vo atributo protegido llamado IsWorking  con el tipo de dato bool
    protected bool IsWorking { get; set; }

    //11vo atributo privado llamado salary con el tipo de dato double
    private double Salary { get; set; }

    //7mo atributo publico llamado shift con el tipo de dato string
    public string Shift { get; set; }

    // Constructor
    public Barista(string name)
    {
        Name = name;
        TotalSales = 0;
        IsWorking = true;
        Salary = 1500;
        Shift = "Mañana";
    }

        // Métodos sin parámetros

    // 1er método ShowInfo, sirve para mostrar el nombre del barista y la cantidad total de ventas realizadas
    public void ShowInfo() => Console.WriteLine($"Barista: {Name} - Ventas totales: {TotalSales}");

    // 2do método StartShift, sirve para indicar que el barista ha comenzado su turno de trabajo
    public void StartShift() => Console.WriteLine($"{Name} comenzó su turno.");

    // 3er método EndShift, sirve para indicar que el barista ha terminado su turno
    public void EndShift() => Console.WriteLine($"{Name} terminó su turno.");

    // 4to método TakeBreak, sirve para mostrar que el barista está tomando un descanso
    public void TakeBreak() => Console.WriteLine($"{Name} está tomando un descanso.");

    // 5to método CleanArea, sirve para mostrar que el barista está limpiando su zona de trabajo
    public void CleanArea() => Console.WriteLine($"{Name} está limpiando su área de trabajo.");


    // Métodos con parámetros

    // 6to método PrepareDrink, sirve para simular que el barista prepara una bebida y registra la venta
    public void PrepareDrink(Drink drink)
    {
        Console.WriteLine($"{Name} está preparando {drink.Name}");
        drink.Prepare();
        RegisterSale(drink);
    }

    // 7mo método RegisterSale, sirve para aumentar el número de ventas del barista y mostrar la venta registrada
    private void RegisterSale(Drink drink)
    {
        TotalSales++;
        Console.WriteLine($"Venta registrada: {drink.Name}. Total ventas: {TotalSales}");
    }

    // 8vo método ReceiveSalary, sirve para aumentar el salario del barista según la cantidad recibida
    public void ReceiveSalary(double amount) => Salary += amount;

    // 9no método ChangeShift, sirve para cambiar el turno actual del barista (mañana, tarde o noche)
    public void ChangeShift(string newShift) => Shift = newShift;

    // 10mo método EvaluateDrink, sirve para que el barista dé su opinión sobre una bebida
    public void EvaluateDrink(string feedback) => Console.WriteLine($"Opinión del barista: {feedback}");



}