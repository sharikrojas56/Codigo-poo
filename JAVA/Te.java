// Clase Te
public class Te extends Drink {

    // Atributos

    //8vo atributo privado llamado flavor con el tipo de dato string
    private String flavor;

    //6to atributo protegido llamado isherbal con el tipo de dato bool
    protected boolean isHerbal;

    //9no atributo privado llamado OriginCountry con el tipo de dato string
    private String originCountry;

    //5to atributo publico llamado WithHoney con el tipo de dato bool
    public boolean withHoney;

    //7mo atributo protegido llamado color con el tipo de dato string
    protected String color;

    // Constructor
    public Te(String flavor, double price) {
        super("Té", price);
        this.flavor = flavor;
        this.isHerbal = false;
        this.originCountry = "China";
        this.withHoney = false;
        this.color = "Verde";
    }

    // Métodos GET y SET para los atributos privados
    public String getFlavor() {
        return flavor;
    }

    public void setFlavor(String flavor) {
        this.flavor = flavor;
    }

    public String getOriginCountry() {
        return originCountry;
    }

    public void setOriginCountry(String originCountry) {
        this.originCountry = originCountry;
    }

    // Métodos sin parámetros

    // 1er método Override llamado Prepare, sirve para mostrar que se está preparando un té según su sabor
    @Override
    public void prepare() {
        System.out.println("Preparando un té con sabor " + flavor);
    }

    // 2do método AddHoney, sirve para indicar que se le agregó miel al té
    public void addHoney() {
        withHoney = true;
    }

    // 3er método BoilWater, sirve para mostrar que se está hirviendo el agua para preparar el té
    public void boilWater() {
        System.out.println("Hirviendo agua para el té.");
    }

    // 4to método Steep, sirve para indicar que la bolsita de té se está dejando reposar en el agua caliente
    public void steep() {
        System.out.println("Dejando reposar la bolsita de té.");
    }

    // 5to método ServeCold, sirve para mostrar que el té se está sirviendo frío
    public void serveCold() {
        System.out.println("Sirviendo té frío.");
    }

    // Métodos con parámetros

    // 6to método ChangeFlavor, sirve para cambiar el sabor del té (por ejemplo, de verde a manzanilla)
    public void changeFlavor(String newFlavor) {
        flavor = newFlavor;
    }

    // 7mo método SetHerbal, sirve para indicar si el té es herbal o no
    public void setHerbal(boolean herbal) {
        isHerbal = herbal;
    }

    // 8vo método SetOriginCountry, sirve para asignar el país de origen del té
    public void setOriginCountry(String country) {
        originCountry = country;
    }

    // 9no método ChangeColor, sirve para cambiar el color del té (por ejemplo, verde, rojo o negro)
    public void changeColor(String color) {
        this.color = color;
    }

    // 10mo método Override ShowInfo, sirve para mostrar el nombre, sabor y precio del té en pantalla
    @Override
    public String showInfo() {
        return name + " (" + flavor + ") - Precio: $" + price;
    }
}
