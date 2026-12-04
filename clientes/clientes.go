package clientes

import (
	"bufio"   // Permite leer textos con espacios.
	"errors"  // Permite crear mensajes de error.
	"fmt"     // Permite mostrar información.
	"os"      // Permite acceder a la entrada de la terminal.
	"sort"    // Permite ordenar los clientes.
	"strings" // Permite limpiar espacios innecesarios.
)

// ==================================================
// 1. STRUCT Y ENCAPSULACION
// ==================================================

// Cliente representa a un cliente de la pilonera.
// Los atributos empiezan con minúscula para impedir
// su modificación directa desde otros paquetes.
type Cliente struct {
	nombre   string
	cedula   string
	telefono string
}

// ==================================================
// 2. ALMACENAMIENTO EN MEMORIA
// ==================================================

// registroClientes almacena clientes utilizando su cédula
// como clave única para facilitar las búsquedas.
// El puntero permite modificar el cliente almacenado.
var registroClientes = make(map[string]*Cliente)

// validadorEliminacion consulta los pedidos sin importar ese paquete,
// evitando una dependencia circular entre clientes y pedidos.
var validadorEliminacion func(string) bool

// ConfigurarValidadorEliminacion recibe una funcion que indica si
// el cliente tiene pedidos asociados, incluso pedidos cerrados.
func ConfigurarValidadorEliminacion(tienePedidos func(string) bool) {
	validadorEliminacion = tienePedidos
}

// ==================================================
// 3. CONSTRUCTOR
// ==================================================

// NewCliente crea un cliente y valida sus datos.
// Devuelve un puntero al cliente o un error.
func NewCliente(nombre, cedula, telefono string) (*Cliente, error) {

	// Elimina espacios innecesarios.
	cedula = strings.TrimSpace(cedula)

	// La cédula debe contener exactamente 10 dígitos.
	if len(cedula) != 10 {
		return nil, errors.New("la cedula debe tener 10 digitos")
	}

	// Comprueba que todos los caracteres sean números.
	for _, caracter := range cedula {
		if caracter < '0' || caracter > '9' {
			return nil, errors.New("la cedula solo debe contener numeros")
		}
	}

	// Crea el cliente utilizando su identificación.
	cliente := &Cliente{cedula: cedula}

	// Utiliza los setters para validar el nombre.
	if err := cliente.SetNombre(nombre); err != nil {
		return nil, err
	}

	// Utiliza los setters para validar el teléfono.
	if err := cliente.SetTelefono(telefono); err != nil {
		return nil, err
	}

	// Devuelve el cliente creado sin errores.
	return cliente, nil
}

// ==================================================
// 4. GETTERS
// ==================================================

// Nombre devuelve el nombre del cliente.
func (c Cliente) Nombre() string {
	return c.nombre
}

// Cedula devuelve la identificación del cliente.
func (c Cliente) Cedula() string {
	return c.cedula
}

// Telefono devuelve el teléfono del cliente.
func (c Cliente) Telefono() string {
	return c.telefono
}

// ==================================================
// 5. SETTERS
// ==================================================

// SetNombre modifica el nombre después de validarlo.
// Utiliza un receptor puntero para modificar el objeto.
func (c *Cliente) SetNombre(nombre string) error {

	nombre = strings.TrimSpace(nombre)

	// Evita registrar nombres vacíos.
	if nombre == "" {
		return errors.New("el nombre no puede estar vacio")
	}

	// Actualiza el atributo del cliente.
	c.nombre = nombre

	return nil
}

// SetTelefono modifica el teléfono después de validarlo.
func (c *Cliente) SetTelefono(telefono string) error {

	telefono = strings.TrimSpace(telefono)

	// Comprueba la longitud del teléfono.
	if len(telefono) < 9 || len(telefono) > 10 {
		return errors.New("el telefono debe tener 9 o 10 digitos")
	}

	// Verifica que solamente contenga números.
	for _, caracter := range telefono {
		if caracter < '0' || caracter > '9' {
			return errors.New("el telefono solo debe contener numeros")
		}
	}

	// Actualiza el teléfono del cliente.
	c.telefono = telefono

	return nil
}

// ==================================================
// 6. METODOS DEL CLIENTE
// ==================================================

// Resumen devuelve los datos del cliente como texto.
// Este método permitirá implementar una interfaz común.
func (c Cliente) Resumen() string {

	return fmt.Sprintf(
		"Nombre: %s | Cedula: %s | Telefono: %s",
		c.nombre,
		c.cedula,
		c.telefono,
	)
}

// ==================================================
// 7. OPERACIONES DE GESTION
// ==================================================

// RegistrarCliente crea y almacena un nuevo cliente.
func RegistrarCliente(nombre, cedula, telefono string) error {

	// Crea el cliente mediante el constructor.
	cliente, err := NewCliente(nombre, cedula, telefono)

	// Comprueba si ocurrió un error.
	if err != nil {
		return err
	}

	// Evita registrar dos clientes con la misma cédula.
	if _, existe := registroClientes[cliente.Cedula()]; existe {
		return errors.New("ya existe un cliente con esa cedula")
	}

	// Guarda el cliente en el map.
	registroClientes[cliente.Cedula()] = cliente

	return nil
}

// ConsultarCliente busca un cliente por su cédula.
func ConsultarCliente(cedula string) (*Cliente, error) {

	// Busca la cédula dentro del map.
	cliente, existe := registroClientes[strings.TrimSpace(cedula)]

	// Devuelve un error si el cliente no existe.
	if !existe {
		return nil, errors.New("cliente no encontrado")
	}

	return cliente, nil
}

// ListarClientes devuelve todos los clientes registrados.
func ListarClientes() []*Cliente {

	// Crea un slice para almacenar los resultados.
	lista := make([]*Cliente, 0, len(registroClientes))

	// Recorre los clientes almacenados en el map.
	for _, cliente := range registroClientes {

		// Agrega cada cliente al slice.
		lista = append(lista, cliente)
	}

	// Ordena por cédula porque los maps no garantizan orden.
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].Cedula() < lista[j].Cedula()
	})

	return lista
}

// ActualizarCliente modifica el nombre y teléfono.
func ActualizarCliente(cedula, nombre, telefono string) error {

	// Busca el cliente que se desea modificar.
	cliente, err := ConsultarCliente(cedula)

	if err != nil {
		return err
	}

	// Crea una copia para validar todos los cambios antes
	// de modificar el cliente original.
	copia := *cliente

	if err := copia.SetNombre(nombre); err != nil {
		return err
	}

	if err := copia.SetTelefono(telefono); err != nil {
		return err
	}

	// Actualiza el cliente solo si ambos datos son válidos.
	*cliente = copia

	return nil
}

// EliminarCliente elimina un cliente del registro.
func EliminarCliente(cedula string) error {

	// Comprueba que el cliente exista.
	cliente, err := ConsultarCliente(cedula)

	if err != nil {
		return err
	}

	// Protege el historial comercial antes de eliminar el cliente.
	if validadorEliminacion == nil {
		return errors.New("no se ha configurado la validacion de pedidos")
	}
	if validadorEliminacion(cliente.Cedula()) {
		return errors.New("no se puede eliminar un cliente con pedidos asociados")
	}

	// Elimina el registro utilizando su clave.
	delete(registroClientes, cliente.Cedula())

	return nil
}

// ==================================================
// 8. MENU DEL MODULO
// ==================================================

// GestionarClientes presenta las opciones del módulo.
func GestionarClientes() {

	// El lector permite ingresar nombres completos.
	lector := bufio.NewScanner(os.Stdin)

	// Función auxiliar para leer datos desde la terminal.
	leer := func(mensaje string) string {
		fmt.Print(mensaje)

		if lector.Scan() {
			return strings.TrimSpace(lector.Text())
		}

		return ""
	}

	// Mantiene activo el menú hasta seleccionar salir.
	for {

		fmt.Println("\n===== GESTION DE CLIENTES =====")
		fmt.Println("1. Registrar cliente")
		fmt.Println("2. Consultar cliente")
		fmt.Println("3. Listar clientes")
		fmt.Println("4. Actualizar cliente")
		fmt.Println("5. Eliminar cliente")
		fmt.Println("0. Regresar al menu principal")

		opcion := leer("Seleccione una opcion: ")

		// Regresa al menú si se cierra la entrada.
		if opcion == "" && lector.Err() != nil {
			fmt.Println("Error:", lector.Err())
			return
		}

		switch opcion {

		case "1":

			nombre := leer("Ingrese el nombre completo: ")
			cedula := leer("Ingrese la cedula: ")
			telefono := leer("Ingrese el telefono: ")

			err := RegistrarCliente(nombre, cedula, telefono)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Cliente registrado correctamente.")
			}

		case "2":

			cedula := leer("Ingrese la cedula: ")

			cliente, err := ConsultarCliente(cedula)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println(cliente.Resumen())
			}

		case "3":

			lista := ListarClientes()

			if len(lista) == 0 {
				fmt.Println("No existen clientes registrados.")
			} else {

				fmt.Println("\n===== CLIENTES REGISTRADOS =====")

				for i, cliente := range lista {
					fmt.Printf("%d. %s\n", i+1, cliente.Resumen())
				}
			}

		case "4":

			cedula := leer("Ingrese la cedula del cliente: ")
			nombre := leer("Ingrese el nuevo nombre: ")
			telefono := leer("Ingrese el nuevo telefono: ")

			err := ActualizarCliente(cedula, nombre, telefono)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Cliente actualizado correctamente.")
			}

		case "5":

			cedula := leer("Ingrese la cedula del cliente: ")

			err := EliminarCliente(cedula)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Cliente eliminado correctamente.")
			}

		case "0":

			// Finaliza el módulo y regresa al menú principal.
			return

		default:

			fmt.Println("Opcion no valida.")
		}
	}
}
