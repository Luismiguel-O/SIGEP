package main

import (
	"fmt"

	"sigep/clientes"
	"sigep/entregas"
	"sigep/pagos"
	"sigep/pedidos"
	"sigep/plantas"
	"sigep/produccion"
	"sigep/stock"
)

// =====================================================
// 1. INTERFAZ Y POLIMORFISMO
// =====================================================

// Resumible define un comportamiento comun para
// diferentes estructuras del sistema.
//
// Los clientes, pedidos, pagos y lotes de stock
// implementan implicitamente esta interfaz.
type Resumible interface {
	Resumen() string
}

// MostrarResumenes demuestra el polimorfismo.
//
// Recibe un slice de interfaces y permite mostrar
// objetos de diferentes tipos mediante el mismo metodo.
func MostrarResumenes(elementos []Resumible) {

	if len(elementos) == 0 {
		fmt.Println("No existen registros.")
		return
	}

	for _, elemento := range elementos {
		fmt.Println(elemento.Resumen())
	}
}

// =====================================================
// 2. REPORTE GENERAL
// =====================================================

// GenerarReporteGeneral integra la informacion comercial,
// financiera y de inventario de los diferentes paquetes.
func GenerarReporteGeneral() {

	listaClientes := clientes.ListarClientes()
	listaPedidos := pedidos.ListarPedidos()
	listaStock := stock.ListarStock()

	// Slice polimorfico que almacena diferentes
	// estructuras mediante una interfaz comun.
	var registros []Resumible

	// Contadores comerciales.
	var pedidosActivos int
	var pedidosEntregados int
	var pedidosParciales int
	var pedidosCancelados int
	var pedidosCanceladosParcialmente int
	var totalPagos int

	// Contadores de inventario.
	var plantasDisponibles int
	var plantasGerminacion int
	var plantasCrecimiento int

	// Los importes se almacenan en milesimas de dolar
	// para evitar errores de precision monetaria.
	var totalOriginal int64
	var totalExigible int64
	var totalAbonado int64
	var totalDevuelto int64
	var totalPendiente int64
	var devolucionesPendientes int64

	// Incorporamos los clientes al reporte polimorfico.
	for _, cliente := range listaClientes {
		registros = append(registros, cliente)
	}

	// Procesamos todos los pedidos, incluyendo
	// aquellos que fueron cancelados.
	for _, pedido := range listaPedidos {

		registros = append(registros, pedido)

		switch pedido.Estado() {

		case "Entregado":
			pedidosEntregados++

		case "Entregado parcialmente":
			pedidosParciales++

		case "Cancelado":
			if pedido.CantidadCancelada() < pedido.Cantidad() {
				pedidosCanceladosParcialmente++
			} else {
				pedidosCancelados++
			}

		default:
			pedidosActivos++
		}

		// Conservamos el importe original y calculamos
		// el importe exigible despues de cancelaciones.
		totalOriginal += pedido.TotalMilesimas()
		totalExigible += pedido.ImporteExigible()

		totalAbonado += pagos.TotalAbonado(pedido.Numero())
		totalDevuelto += pagos.TotalDevuelto(pedido.Numero())

		saldo, err := pagos.SaldoPendiente(pedido.Numero())

		if err != nil {
			fmt.Println("Error al consultar saldo:", err)
			return
		}

		totalPendiente += saldo

		devolucion, err := pagos.DevolucionPendiente(
			pedido.Numero(),
		)

		if err != nil {
			fmt.Println("Error al consultar devolucion:", err)
			return
		}

		devolucionesPendientes += devolucion

		// Recuperamos el historial de pagos del pedido.
		listaPagos, err := pagos.ListarPagos(pedido.Numero())

		if err != nil {
			fmt.Println("Error al consultar pagos:", err)
			return
		}

		for _, pago := range listaPagos {

			registros = append(registros, pago)
			totalPagos++
		}
	}

	// Procesamos los lotes del inventario.
	for _, lote := range listaStock {

		registros = append(registros, lote)

		switch lote.Estado() {

		case "Disponible":
			plantasDisponibles += lote.Cantidad()

		case "En germinacion":
			plantasGerminacion += lote.Cantidad()

		case "En crecimiento":
			plantasCrecimiento += lote.Cantidad()
		}
	}

	// El ingreso neto descuenta las devoluciones
	// que efectivamente fueron realizadas.
	totalNeto := totalAbonado - totalDevuelto

	fmt.Println("\n========================================")
	fmt.Println("       REPORTE GENERAL DE SIGEP")
	fmt.Println("========================================")

	fmt.Println("\n----- RESUMEN COMERCIAL -----")

	fmt.Println("Clientes registrados:", len(listaClientes))
	fmt.Println("Pedidos registrados:", len(listaPedidos))
	fmt.Println("Pedidos activos:", pedidosActivos)
	fmt.Println("Pedidos entregados:", pedidosEntregados)
	fmt.Println("Pedidos parcialmente entregados:", pedidosParciales)
	fmt.Println("Pedidos cancelados totalmente:", pedidosCancelados)
	fmt.Println("Pedidos con saldo cancelado:", pedidosCanceladosParcialmente)
	fmt.Println("Entregas realizadas:", len(entregas.ListarEntregas()))
	fmt.Println("Abonos registrados:", totalPagos)

	fmt.Println("\n----- RESUMEN FINANCIERO -----")

	fmt.Printf(
		"Importe original de pedidos: $%.3f\n",
		float64(totalOriginal)/1000,
	)

	fmt.Printf(
		"Importe cancelado: $%.3f\n",
		float64(totalOriginal-totalExigible)/1000,
	)

	fmt.Printf(
		"Importe exigible: $%.3f\n",
		float64(totalExigible)/1000,
	)

	fmt.Printf(
		"Total abonado: $%.3f\n",
		float64(totalAbonado)/1000,
	)

	fmt.Printf(
		"Devoluciones realizadas: $%.3f\n",
		float64(totalDevuelto)/1000,
	)

	fmt.Printf(
		"Ingreso neto recibido: $%.3f\n",
		float64(totalNeto)/1000,
	)

	fmt.Printf(
		"Saldo pendiente de cobro: $%.3f\n",
		float64(totalPendiente)/1000,
	)

	fmt.Printf(
		"Devoluciones pendientes: $%.3f\n",
		float64(devolucionesPendientes)/1000,
	)

	fmt.Println("\n----- RESUMEN DE INVENTARIO -----")

	fmt.Println("Lotes registrados:", len(listaStock))
	fmt.Println("Plantas disponibles:", plantasDisponibles)
	fmt.Println("Plantas estimadas en germinacion:", plantasGerminacion)
	fmt.Println("Plantas estimadas en crecimiento:", plantasCrecimiento)

	fmt.Println("\n----- DETALLE DE REGISTROS -----")

	// Aplicacion practica del polimorfismo:
	// una sola funcion procesa diferentes estructuras.
	MostrarResumenes(registros)

	fmt.Println("========================================")
}

// =====================================================
// 3. MENU PRINCIPAL
// =====================================================

// main constituye el punto de entrada del programa.
//
// Cada opcion invoca las funcionalidades de un paquete
// independiente, manteniendo una arquitectura modular.
func main() {

	for {

		fmt.Println("\n========================================")
		fmt.Println("                 SIGEP")
		fmt.Println(" SISTEMA DE GESTION DE PEDIDOS DE PLANTAS")
		fmt.Println("========================================")
		fmt.Println("1. Gestion de clientes")
		fmt.Println("2. Catalogo de plantas")
		fmt.Println("3. Gestion de pedidos")
		fmt.Println("4. Gestion de produccion")
		fmt.Println("5. Gestion de pagos")
		fmt.Println("6. Gestion de entregas")
		fmt.Println("7. Reporte general")
		fmt.Println("8. Gestion de stock")
		fmt.Println("0. Salir del sistema")
		fmt.Println("========================================")
		fmt.Print("Seleccione una opcion: ")

		var opcion int

		// Validamos que la opcion ingresada sea numerica.
		if _, err := fmt.Scan(&opcion); err != nil {
			fmt.Println("Error: opcion no valida.")
			return
		}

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
			GenerarReporteGeneral()

		case 8:
			stock.GestionarStock()

		case 0:

			fmt.Println("\nGracias por utilizar SIGEP.")
			fmt.Println("Sistema finalizado correctamente.")

			return

		default:

			fmt.Println("Opcion no valida. Intente nuevamente.")
		}
	}
}
