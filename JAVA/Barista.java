// Clase Barista
public class Barista {

    // Atributos

    // 6to atributo publico llamado name con el tipo dto string
    public String name;

    //10mo atributo privado llamado TotalSales con el tipo de dato int
    private int totalSales;

    //8vo atributo protegido llamado IsWorking  con el tipo de dato bool
    protected boolean isWorking;

    //11vo atributo privado llamado salary con el tipo de dato double
    private double salary;

    //7mo atributo publico llamado shift con el tipo de dato string
    public String shift;

    // Constructor
    public Barista(String name) {
        this.name = name;
        this.totalSales = 0;
        this.isWorking = true;
        this.salary = 1500;
        this.shift = "Mañana";
    }

    // Métodos GET y SET para los atributos privados
    public int getTotalSales() {
        return totalSales;
    }

    public void setTotalSales(int totalSales) {
        this.totalSales = totalSales;
    }

    public double getSalary() {
        return salary;
    }

    public void setSalary(double salary) {
        this.salary = salary;
    }

    // Métodos sin parámetros

    // 1er método ShowInfo, sirve para mostrar el nombre del barista y la cantidad total de ventas realizadas
    public void showInfo() {
        System.out.println("Barista: " + name + " - Ventas totales: " + totalSales);
    }

    // 2do método StartShift, sirve para indicar que el barista ha comenzado su turno de trabajo
    public void startShift() {
        System.out.println(name + " comenzó su turno.");
    }

    // 3er método EndShift, sirve para indicar que el barista ha terminado su turno
    public void endShift() {
        System.out.println(name + " terminó su turno.");
    }

    // 4to método TakeBreak, sirve para mostrar que el barista está tomando un descanso
    public void takeBreak() {
        System.out.println(name + " está tomando un descanso.");
    }

    // 5to método CleanArea, sirve para mostrar que el barista está limpiando su zona de trabajo
    public void cleanArea() {
        System.out.println(name + " está limpiando su área de trabajo.");
    }

    // Métodos con parámetros

    // 6to método PrepareDrink, sirve para simular que el barista prepara una bebida y registra la venta
    public void prepareDrink(Drink drink) {
        System.out.println(name + " está preparando " + drink.name);
        drink.prepare();
        registerSale(drink);
    }

    // 7mo método RegisterSale, sirve para aumentar el número de ventas del barista y mostrar la venta registrada
    private void registerSale(Drink drink) {
        totalSales++;
        System.out.println("Venta registrada: " + drink.name + ". Total ventas: " + totalSales);
    }

    // 8vo método ReceiveSalary, sirve para aumentar el salario del barista según la cantidad recibida
    public void receiveSalary(double amount) {
        salary += amount;
    }

    // 9no método ChangeShift, sirve para cambiar el turno actual del barista (mañana, tarde o noche)
    public void changeShift(String newShift) {
        shift = newShift;
    }

    // 10mo método EvaluateDrink, sirve para que el barista dé su opinión sobre una bebida
    public void evaluateDrink(String feedback) {
        System.out.println("Opinión del barista: " + feedback);
    }
}
