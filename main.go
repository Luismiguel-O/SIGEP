package main

import (
	"fmt"
	"sigep/clientes"
	"sigep/entregas"
	"sigep/pagos"
	"sigep/pedidos"
	"sigep/plantas"
	"sigep/produccion"
)

// ==================================================
// 1. INTERFAZ COMUN
// ==================================================

// Resumible define un comportamiento comun para las
// diferentes estructuras del sistema.
//
// Cualquier estructura que implemente Resumen()
// satisface automaticamente esta interfaz.
type Resumible interface {
	Resumen() string
}

// ==================================================
// 2. POLIMORFISMO
// ==================================================

// MostrarResumenes recibe un slice de interfaces.
//
// Esto permite procesar objetos de diferentes tipos,
// como clientes, pedidos y pagos, mediante una misma
// funcion, sin conocer su estructura interna.
func MostrarResumenes(elementos []Resumible) {

	if len(elementos) == 0 {
		fmt.Println("No existen registros.")
		return
	}

	// Cada objeto ejecuta su propia implementacion
	// del metodo Resumen(). Esto es polimorfismo.
	for _, elemento := range elementos {
		fmt.Println(elemento.Resumen())
	}
}

// ==================================================
// 3. REPORTE GENERAL DEL SISTEMA
// ==================================================

// GenerarReporteGeneral recupera informacion de
// diferentes modulos y utiliza la interfaz Resumible
// para presentar los registros de manera uniforme.
func GenerarReporteGeneral() {

	fmt.Println("\n===== REPORTE GENERAL DE SIGEP =====")

	// Recupera los registros almacenados en memoria.
	listaClientes := clientes.ListarClientes()
	listaPedidos := pedidos.ListarPedidos()

	// Slice que admite diferentes tipos de objetos
	// siempre que implementen la interfaz Resumible.
	var registros []Resumible

	// Contadores para el resumen general.
	var totalPagos int
	var pedidosEntregados int
	var pedidosParciales int
	var pedidosCancelados int
	var pedidosActivos int
	var totalVentas int64
	var totalAbonado int64
	var totalPendiente int64

	// Agrega los clientes al slice de interfaces.
	for _, cliente := range listaClientes {
		registros = append(registros, cliente)
	}

	// Recorre todos los pedidos registrados.
	for _, pedido := range listaPedidos {

		// Agrega un objeto de tipo Pedido al mismo
		// slice donde se almacenaron los clientes.
		registros = append(registros, pedido)

		// Clasifica los pedidos segun su estado.
		switch pedido.Estado() {

		case "Entregado":
			pedidosEntregados++

		case "Entregado parcialmente":
			pedidosParciales++

		case "Cancelado":
			pedidosCancelados++

		default:
			pedidosActivos++
		}

		// Los pedidos cancelados no se incluyen
		// en los importes comerciales vigentes.
		if pedido.Estado() != "Cancelado" {

			totalVentas += pedido.TotalMilesimas()

			totalAbonado += pagos.TotalAbonado(
				pedido.Numero(),
			)

			// Recupera el saldo y controla errores.
			saldo, err := pagos.SaldoPendiente(
				pedido.Numero(),
			)

			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			totalPendiente += saldo
		}

		// Recupera el historial de pagos del pedido.
		listaPagos, err := pagos.ListarPagos(
			pedido.Numero(),
		)

		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		// Agrega objetos de tipo Pago al mismo slice
		// que contiene clientes y pedidos.
		for _, pago := range listaPagos {

			registros = append(registros, pago)

			totalPagos++
		}
	}

	// ==============================================
	// RESUMEN ESTADISTICO
	// ==============================================

	fmt.Println("\n===== RESUMEN ESTADISTICO =====")

	fmt.Println("Clientes registrados:", len(listaClientes))
	fmt.Println("Pedidos registrados:", len(listaPedidos))
	fmt.Println("Pedidos activos:", pedidosActivos)
	fmt.Println("Pedidos parcialmente entregados:", pedidosParciales)
	fmt.Println("Pedidos entregados:", pedidosEntregados)
	fmt.Println("Pedidos cancelados:", pedidosCancelados)
	fmt.Println("Pagos registrados:", totalPagos)

	// ==============================================
	// RESUMEN FINANCIERO
	// ==============================================

	fmt.Println("\n===== RESUMEN FINANCIERO =====")

	// Los calculos se realizan con numeros enteros
	// y se convierten a dolares para su presentacion.
	fmt.Printf(
		"Valor total de pedidos vigentes: $%.3f\n",
		float64(totalVentas)/1000,
	)

	fmt.Printf(
		"Total abonado en pedidos vigentes: $%.3f\n",
		float64(totalAbonado)/1000,
	)

	fmt.Printf(
		"Total pendiente de cobro: $%.3f\n",
		float64(totalPendiente)/1000,
	)

	// ==============================================
	// DEMOSTRACION DE POLIMORFISMO
	// ==============================================

	fmt.Println("\n===== REGISTROS DEL SISTEMA =====")

	// Una sola funcion procesa objetos de tres
	// estructuras diferentes mediante la interfaz.
	MostrarResumenes(registros)

	fmt.Println("\n===== FIN DEL REPORTE =====")
}

// ==================================================
// 4. MENU PRINCIPAL
// ==================================================

// main es el punto de entrada del programa.
func main() {

	// Mantiene el sistema activo hasta seleccionar 0.
	for {

		fmt.Println("\n===== SISTEMA SIGEP =====")
		fmt.Println("1. Gestion de clientes")
		fmt.Println("2. Gestion de plantas")
		fmt.Println("3. Gestion de pedidos")
		fmt.Println("4. Gestion de produccion")
		fmt.Println("5. Gestion de pagos")
		fmt.Println("6. Gestion de entregas")
		fmt.Println("7. Reporte general del sistema")
		fmt.Println("0. Salir")

		var opcion int

		fmt.Print("Seleccione una opcion: ")

		// Lee y valida la entrada del usuario.
		_, err := fmt.Scan(&opcion)

		if err != nil {
			fmt.Println("Error al leer la opcion.")
			return
		}

		// Ejecuta el modulo seleccionado.
		switch opcion {

		case 1:
			clientes.GestionarClientes()

		case 2:
			plantas.GestionarPlantas()

		case 3:
			pedidos.GestionarPedidos()

		case 4:
			produccion.GestionarProduccion()

		case 5:
			pagos.GestionarPagos()

		case 6:
			entregas.GestionarEntregas()

		case 7:
			// Ejecuta el reporte que demuestra
			// interfaces y polimorfismo.
			GenerarReporteGeneral()

		case 0:
			fmt.Println("Gracias por utilizar SIGEP.")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}
