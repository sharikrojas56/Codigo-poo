using System;

public class Te : Drink
{
    // Atributos

    //8vo atributo privado llamado flavor con el tipo de dato string
    private string Flavor { get; set; }

    //6to atributo protegido llamado isherbal con el tipo de dato bool
    protected bool IsHerbal { get; set; }

    //9no atributo privado llamado OriginCountry con el tipo de dato string
    private string OriginCountry { get; set; }

    //5to atributo publico llamado WithHoney con el tipo de dato bool
    public bool WithHoney { get; set; }

    //7mo atributo protegido llamado color con el tipo de dato string
    protected string Color { get; set; }

    // Constructor
    public Te(string flavor, double price) : base("Té", price)
    {
        Flavor = flavor;
        IsHerbal = false;
        OriginCountry = "China";
        WithHoney = false;
        Color = "Verde";
    }
        // Métodos sin parámetros

    // 1er método Override llamado Prepare, sirve para mostrar que se está preparando un té según su sabor
    public override void Prepare() => Console.WriteLine($"Preparando un té con sabor {Flavor}");

    // 2do método AddHoney, sirve para indicar que se le agregó miel al té
    public void AddHoney() => WithHoney = true;

    // 3er método BoilWater, sirve para mostrar que se está hirviendo el agua para preparar el té
    public void BoilWater() => Console.WriteLine("Hirviendo agua para el té.");

    // 4to método Steep, sirve para indicar que la bolsita de té se está dejando reposar en el agua caliente
    public void Steep() => Console.WriteLine("Dejando reposar la bolsita de té.");

    // 5to método ServeCold, sirve para mostrar que el té se está sirviendo frío
    public void ServeCold() => Console.WriteLine("Sirviendo té frío.");


    // Métodos con parámetros

    // 6to método ChangeFlavor, sirve para cambiar el sabor del té (por ejemplo, de verde a manzanilla)
    public void ChangeFlavor(string newFlavor) => Flavor = newFlavor;

    // 7mo método SetHerbal, sirve para indicar si el té es herbal o no
    public void SetHerbal(bool herbal) => IsHerbal = herbal;

    // 8vo método SetOriginCountry, sirve para asignar el país de origen del té
    public void SetOriginCountry(string country) => OriginCountry = country;

    // 9no método ChangeColor, sirve para cambiar el color del té (por ejemplo, verde, rojo o negro)
    public void ChangeColor(string color) => Color = color;

    // 10mo método Override ShowInfo, sirve para mostrar el nombre, sabor y precio del té en pantalla
    public override string ShowInfo() => $"{Name} ({Flavor}) - Precio: ${Price}";

}
