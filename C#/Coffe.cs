using System;

public class Coffe : Drink
{
    // Atributos

    //4to atributo privado llamado type con tipo de dato string
    private string Type { get; set; }

    //2do atributo publico llamado beat con el tipo de dato string
    public string Bean { get; set; }

    //3cer atributo protegido llamado roast con el tipo de dato string
    protected string Roast { get; set; }

    //5to atributo privado llamado withmilk con el tipo de dato bool
    private bool WithMilk { get; set; }

    //4to atributo protegido llamado isdecaf con el tipo de dato Bool
    protected bool IsDecaf { get; set; }

    // Constructor
    public Coffe(string type, double price) : base("Café", price)
    {
        Type = type;
        Bean = "Arabica";
        Roast = "Medio";
        WithMilk = false;
        IsDecaf = false;
    }

    // Métodos sin parámetros

    // 1er método Override llamado Prepare, sirve para mostrar el proceso de preparación del café según su tipo
    public override void Prepare() => Console.WriteLine($"Preparando un café tipo {Type}");

    // 2do método GrindBeans, sirve para indicar que se están moliendo los granos de café
    public void GrindBeans() => Console.WriteLine("Molinedo los granos de café.");

    // 3er método Brew, sirve para simular que el café se está preparando con agua caliente
    public void Brew() => Console.WriteLine("Preparando el café con agua caliente.");

    // 4to método ServeHot, sirve para indicar que el café se está sirviendo caliente
    public void ServeHot() => Console.WriteLine("Sirviendo café caliente.");

    // 5to método AddMilkSimple, sirve para agregar leche al café de manera directa
    public void AddMilkSimple() => WithMilk = true;


    // Métodos con parámetros

    // 6to método ChangeType, sirve para cambiar el tipo de café (por ejemplo de Capuchino a Expreso)
    public void ChangeType(string newType) => Type = newType;

    // 7mo método ChangeRoast, sirve para definir el tipo de tueste del café (suave, medio o fuerte)
    public void ChangeRoast(string roast) => Roast = roast;

    // 8vo método SetDecaf, sirve para indicar si el café será descafeinado o no
    public void SetDecaf(bool decaf) => IsDecaf = decaf;

    // 9no método AddMilkOption, sirve para decidir si se le agregará leche según el parámetro recibido
    public void AddMilkOption(bool addMilk) => WithMilk = addMilk;

    // 10mo método Override ShowInfo, sirve para mostrar el nombre, tipo y precio del café en pantalla
    public override string ShowInfo() => $"{Name} ({Type}) - Precio: ${Price}";


}