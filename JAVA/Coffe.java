// Clase Coffee
public class Coffee extends Drink {

    // Atributos

    //4to atributo privado llamado type con tipo de dato string
    private String type;

    //2do atributo publico llamado bean con el tipo de dato string
    public String bean;

    //3cer atributo protegido llamado roast con el tipo de dato string
    protected String roast;

    //5to atributo privado llamado withmilk con el tipo de dato bool
    private boolean withMilk;

    //4to atributo protegido llamado isdecaf con el tipo de dato bool
    protected boolean isDecaf;

    // Constructor
    public Coffee(String type, double price) {
        super("Café", price);
        this.type = type;
        this.bean = "Arabica";
        this.roast = "Medio";
        this.withMilk = false;
        this.isDecaf = false;
    }

    // Métodos GET y SET para los atributos privados
    public String getType() {
        return type;
    }

    public void setType(String type) {
        this.type = type;
    }

    public boolean getWithMilk() {
        return withMilk;
    }

    public void setWithMilk(boolean withMilk) {
        this.withMilk = withMilk;
    }

    // Métodos sin parámetros

    // 1er método Override llamado Prepare, sirve para mostrar el proceso de preparación del café según su tipo
    @Override
    public void prepare() {
        System.out.println("Preparando un café tipo " + type);
    }

    // 2do método GrindBeans, sirve para indicar que se están moliendo los granos de café
    public void grindBeans() {
        System.out.println("Moliendo los granos de café.");
    }

    // 3er método Brew, sirve para simular que el café se está preparando con agua caliente
    public void brew() {
        System.out.println("Preparando el café con agua caliente.");
    }

    // 4to método ServeHot, sirve para indicar que el café se está sirviendo caliente
    public void serveHot() {
        System.out.println("Sirviendo café caliente.");
    }

    // 5to método AddMilkSimple, sirve para agregar leche al café de manera directa
    public void addMilkSimple() {
        withMilk = true;
    }

    // Métodos con parámetros

    // 6to método ChangeType, sirve para cambiar el tipo de café (por ejemplo de Capuchino a Expreso)
    public void changeType(String newType) {
        type = newType;
    }

    // 7mo método ChangeRoast, sirve para definir el tipo de tueste del café (suave, medio o fuerte)
    public void changeRoast(String roast) {
        this.roast = roast;
    }

    // 8vo método SetDecaf, sirve para indicar si el café será descafeinado o no
    public void setDecaf(boolean decaf) {
        this.isDecaf = decaf;
    }

    // 9no método AddMilkOption, sirve para decidir si se le agregará leche según el parámetro recibido
    public void addMilkOption(boolean addMilk) {
        this.withMilk = addMilk;
    }

    // 10mo método Override ShowInfo, sirve para mostrar el nombre, tipo y precio del café en pantalla
    @Override
    public String showInfo() {
        return name + " (" + type + ") - Precio: $" + price;
    }
}
