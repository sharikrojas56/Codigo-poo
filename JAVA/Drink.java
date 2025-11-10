// Clase abstracta Drink
public abstract class Drink {

    // Atributos

    // 1er atributo publico llamado name con el tipo de dato string
    public String name;

    // 1er atributo protegido llamado price con el tipo de dato double
    protected double price;

    //1er atributo privado llamado size con el tipo de dato int
    private int size;

    //2do atributo privado llamado temperature con el tipo de dato string
    private String temperature;

    //2do atributo protegido llamado origin con el tipo de dato string
    protected String origin;

    // 3cer atributo privado llamado HasSugar con el tipo de dato bool
    private boolean hasSugar;

    // Constructor
    public Drink(String name, double price) {
        this.name = name;
        this.price = price;
    }

    // Métodos GET y SET para los atributos privados
    public int getSize() {
        return size;
    }

    public void setSize(int size) {
        this.size = size;
    }

    public String getTemperature() {
        return temperature;
    }

    public void setTemperature(String temperature) {
        this.temperature = temperature;
    }

    public boolean getHasSugar() {
        return hasSugar;
    }

    public void setHasSugar(boolean hasSugar) {
        this.hasSugar = hasSugar;
    }

    // Métodos sin parámetros

    // 1er método abstracto llamado Prepare, sirve para indicar que cada bebida debe definir cómo se prepara
    public abstract void prepare();

    // 2do método AddSugar, sirve para agregar azúcar a la bebida
    public void addSugar() {
        hasSugar = true;
    }

    // 3er método RemoveSugar, sirve para quitar el azúcar de la bebida
    public void removeSugar() {
        hasSugar = false;
    }

    // 4to método mix, sirve para mostrar que se está mezclando la bebida
    public void mix() {
        System.out.println("Mezclando la bebida.");
    }

    // 5to método Serve, sirve para mostrar que la bebida está siendo servida
    public void serve() {
        System.out.println("Sirviendo " + name + ".");
    }

    // Métodos con parámetros

    // 6to método SetTemperature, sirve para establecer la temperatura de la bebida
    public void setTemperatureManual(String temp) {
        this.temperature = temp;
    }

    // 7mo método SetSize, sirve para definir el tamaño de la bebida en mililitros
    public void setSizeManual(int size) {
        this.size = size;
    }

    // 8vo método SetOrigin, sirve para asignar el país o lugar de origen de la bebida
    public void setOrigin(String origin) {
        this.origin = origin;
    }

    // 9no método ShowInfo, sirve para mostrar el nombre y precio de la bebida
    public String showInfo() {
        return name + " - Precio: $" + price;
    }

    // 10mo método Rename, sirve para cambiar el nombre de la bebida
    public void rename(String newName) {
        this.name = newName;
    }
}
