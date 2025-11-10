using System;

public abstract class Drink
{
    // Atributos

    // 1er atributo publico llamado name con el tipo de dato string
    public string Name { get; set; }

    // 1er atributo protegido llamado price con el tipo de dato double
    protected double Price { get; set; }
    //1er atributo privado llamado size con el tipo de dato int
    private int Size { get; set; }

    //2do atributo privado llamado temperature con el tipo de dato string
    private string Temperature { get; set; }

    //2do atributo protegido llamado origin con el tipo de dato string
    protected string Origin { get; set; }
    // 3cer atributo privado llamado Hassugar con el tipo de dato bool
    private bool HasSugar { get; set; }

    // Constructor
    public Drink(string name, double price)
    {
        Name = name;
        Price = price;
    }

    // Métodos sin parámetros

    // 1er método abstracto llamado Prepare, sirve para indicar que cada bebida debe definir cómo se prepara
    public abstract void Prepare();

    // 2do método AddSugar, sirve para agregar azúcar a la bebida
    public void AddSugar() => HasSugar = true;

    // 3er método RemoveSugar, sirve para quitar el azúcar de la bebida
    public void RemoveSugar() => HasSugar = false;

    // 4to método mix, sirve para mostrar que se está mezclando la bebida
    public void mix() => Console.WriteLine("Mezclando la bebida.");

    // 5to método Serve, sirve para mostrar que la bebida está siendo servida
    public void Serve() => Console.WriteLine($"Sirviendo {Name}.");


    // metodos con parametros

    // 6to método SetTemperature, sirve para establecer la temperatura de la bebida
    public void SetTemperature(string temp) => Temperature = temp;

    // 7mo método SetSize, sirve para definir el tamaño de la bebida en mililitros
    public void SetSize(int size) => Size = size;

    // 8vo método SetOrigin, sirve para asignar el país o lugar de origen de la bebida
    public void SetOrigin(string origin) => Origin = origin;

    // 9no método ShowInfo, sirve para mostrar el nombre y precio de la bebida
    public virtual string ShowInfo() => $"{Name} - Precio: ${Price}";

    // 10mo método Rename, sirve para cambiar el nombre de la bebida
    public void Rename(string newName) => Name = newName;

}
