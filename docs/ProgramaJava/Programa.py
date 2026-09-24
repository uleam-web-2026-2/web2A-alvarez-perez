class Celular:

    def _init_(self, marca, modelo):
        self.marca = marca
        self.modelo = modelo
        self.estado = "Apagado"

    def encender(self):
        if self.estado == "Apagado":
            self.estado = "Encendido"
            print("Celular encendido.")
        else:
            print("El celular ya está encendido.")

    def apagar(self):
        if self.estado == "Encendido":
            self.estado = "Apagado"
            print("Celular apagado.")
        else:
            print("No se puede apagar desde el estado:", self.estado)

    def llamar(self):
        if self.estado == "Encendido":
            self.estado = "Llamando"
            print("Realizando llamada...")
        else:
            print("No se puede llamar desde el estado:", self.estado)

    def contesta(self):
        if self.estado == "Llamando":
            self.estado = "En conversación"
            print("La llamada fue contestada.")
        else:
            print("No hay una llamada en curso.")

    def colgar(self):
        if self.estado == "Llamando":
            self.estado = "Encendido"
            print("Llamada cancelada.")
        elif self.estado == "En conversación":
            self.estado = "Encendido"
            print("Llamada finalizada.")
        else:
            print("No se puede colgar desde el estado:", self.estado)

    def mostrar_estado(self):
        print("Estado actual:", self.estado)


# Programa principal
celular = Celular("Samsung", "Galaxy S3")

celular.encender()
print(celular.estado)

celular.llamar()
print(celular.estado)

celular.colgar()
print(celular.estado)

celular.llamar()
print(celular.estado)

celular.contesta()
print(celular.estado)

celular.colgar()
print(celular.estado)

celular.apagar()
print(celular.estado)