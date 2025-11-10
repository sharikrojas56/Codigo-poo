// Clase Customer
public class Customer {

    // Atributos

    //3cer atributo publico llamado name con el tipo de dato string
    public String name;

    // 6to atributo privado llamado money con el tipo de dato double
    private double money;

    //  5to atributo protegido llamado PurchasedDrink es de tipo Drink o sea, puede guardar cualquier bebida
    protected Drink purchasedDrink;

    //7mo atributo privado llamado DrinksBought del tipo de dato int
    private int drinksBought;

    // 4to atributo publico llamado ismember del tipo de dato bool
    public boolean isMember;

    // Constructor
    public Customer(String name, double money) {
        this.name = name;
        this.money = money;
        this.drinksBought = 0;
        this.isMember = false;
    }

    // Métodos GET y SET para los atributos privados
    public double getMoney() {
        return money;
    }

    public void setMoney(double money) {
        this.money = money;
    }

    public int getDrinksBought() {
        return drinksBought;
    }

    public void setDrinksBought(int drinksBought) {
        this.drinksBought = drinksBought;
    }

    // Métodos sin parámetros

    // 1er método ShowInfo, sirve para mostrar el nombre del cliente, su dinero y la bebida que compró
    public void showInfo() {
        System.out.println("Cliente: " + name + " - Dinero: $" + money);
        System.out.println("Bebida comprada: " + purchasedDrink.showInfo());
    }

    // 2do método BecomeMember, sirve para convertir al cliente en miembro del local
    public void becomeMember() {
        isMember = true;
    }

    // 3er método Greet, sirve para mostrar un saludo del cliente por consola
    public void greet() {
        System.out.println("Hola, soy " + name + "!");
    }

    // 4to método RequestMenu, sirve para simular que el cliente pide ver el menú de bebidas
    public void requestMenu() {
        System.out.println("Mostrando menú de bebidas.");
    }

    // 5to método LeaveShop, sirve para indicar que el cliente salió de la tienda
    public void leaveShop() {
        System.out.println(name + " se fue de la tienda.");
    }

    // Métodos con parámetros

    // 6to método AddMoney, sirve para aumentar el dinero del cliente según el valor recibido
    public void addMoney(double amount) {
        money += amount;
    }

    // 7mo método SpendMoney, sirve para reducir el dinero del cliente al gastar una cantidad
    public void spendMoney(double amount) {
        money -= amount;
    }

    // 8vo método BuyDrink, sirve para registrar la bebida que el cliente compró
    public void buyDrink(Drink drink) {
        purchasedDrink = drink;
        drinksBought++;
        System.out.println(name + " compró " + drink.name);
    }

    // 9no método RecommendDrink, sirve para mostrar un mensaje donde el cliente recomienda una bebida
    public void recommendDrink(String drink) {
        System.out.println(name + " recomienda " + drink);
    }

    // 10mo método RateDrink, sirve para que el cliente califique la bebida con estrellas
    public void rateDrink(int stars) {
        System.out.println(name + " calificó la bebida con " + stars + " estrellas.");
    }
}
