class Celular {

    private String marca;
    private String modelo;
    private String estado;

    public Celular(String marca, String modelo) {
        this.marca = marca;
        this.modelo = modelo;
        this.estado = "Apagado";
    }

    public void encender() {
        if (estado.equals("Apagado")) {
            estado = "Encendido";
            System.out.println("Celular encendido.");
        } else {
            System.out.println("El celular ya está encendido.");
        }
    }

    public void apagar() {
        if (estado.equals("Encendido")) {
            estado = "Apagado";
            System.out.println("Celular apagado.");
        } else {
            System.out.println("No se puede apagar desde el estado: " + estado);
        }
    }

    public void llamar() {
        if (estado.equals("Encendido")) {
            estado = "Llamando";
            System.out.println("Realizando llamada...");
        } else {
            System.out.println("No se puede llamar desde el estado: " + estado);
        }
    }

    public void contesta() {
        if (estado.equals("Llamando")) {
            estado = "En conversación";
            System.out.println("La llamada fue contestada.");
        } else {
            System.out.println("No hay una llamada en curso.");
        }
    }

    public void colgar() {
        if (estado.equals("Llamando")) {
            estado = "Encendido";
            System.out.println("Llamada cancelada.");
        }
        else if (estado.equals("En conversación")) {
            estado = "Encendido";
            System.out.println("Llamada finalizada.");
        } else {
            System.out.println("No se puede colgar desde el estado: " + estado);
        }
    }

    public void mostrarEstado() {
        System.out.println("Estado actual: " + estado);
    }

    public static void main(String[] args){
        Celular celularRobert = new Celular("Samsung", "Galaxy S3");
        celularRobert.encender();
        System.out.println(celularRobert.estado);
        celularRobert.llamar();
        System.out.println(celularRobert.estado);
         celularRobert.colgar();
        System.out.println(celularRobert.estado);
        celularRobert.llamar();
        System.out.println(celularRobert.estado);
        celularRobert.contesta();
        System.out.println(celularRobert.estado);
        celularRobert.colgar();
        System.out.println(celularRobert.estado);
        celularRobert.apagar();
        System.out.println(celularRobert.estado);
    }
}