package pagos

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	// Permite recuperar los pedidos y sus importes.
	"sigep/pedidos"

	// Reutiliza la conversion de valores monetarios.
	"sigep/plantas"
)

// ==================================================
// 1. STRUCT PAGO
// ==================================================

// Pago representa un abono realizado por un cliente
// para cubrir el valor de un pedido.
type Pago struct {
	numero        int
	numeroPedido  int
	monto         int64
	fecha         time.Time
	formaPago     string
	referencia    string
	observaciones string
}

// ==================================================
// 2. ALMACENAMIENTO EN MEMORIA
// ==================================================

// Cada pedido puede tener varios pagos.
// El map identifica el pedido y el slice almacena
// todos los abonos asociados.
var registroPagos = make(map[int][]*Pago)

// Contador para generar numeros automaticos de pago.
var ultimoNumeroPago int

// ==================================================
// 3. CONSTRUCTOR
// ==================================================

// NewPago crea un pago y valida sus datos.
// El monto se almacena en milesimas de dolar para
// evitar errores de precision con numeros decimales.
func NewPago(
	numeroPedido int,
	monto int64,
	formaPago string,
	referencia string,
	observaciones string,
) (*Pago, error) {

	// Comprueba que el pedido exista.
	pedido, err := pedidos.ConsultarPedido(numeroPedido)

	if err != nil {
		return nil, err
	}

	// No permite registrar pagos de pedidos cancelados.
	if pedido.Estado() == "Cancelado" {
		return nil, errors.New("el pedido se encuentra cancelado")
	}

	// Calcula el saldo real utilizando los pagos anteriores.
	saldo, err := SaldoPendiente(numeroPedido)

	if err != nil {
		return nil, err
	}

	// Comprueba que el abono sea positivo.
	if monto <= 0 {
		return nil, errors.New("el abono debe ser mayor que cero")
	}

	// Impide que el cliente pague mas de lo adeudado.
	if monto > saldo {
		return nil, errors.New("el abono supera el saldo pendiente")
	}

	// Crea el pago con la fecha actual del sistema.
	pago := &Pago{
		numeroPedido:  numeroPedido,
		monto:         monto,
		fecha:         time.Now(),
		referencia:    strings.TrimSpace(referencia),
		observaciones: strings.TrimSpace(observaciones),
	}

	// Utiliza un setter para validar la forma de pago.
	if err := pago.SetFormaPago(formaPago); err != nil {
		return nil, err
	}

	return pago, nil
}

// ==================================================
// 4. GETTERS
// ==================================================

// Numero devuelve el identificador numerico del pago.
func (p Pago) Numero() int {
	return p.numero
}

// CodigoPago devuelve el identificador formateado.
func (p Pago) CodigoPago() string {
	return fmt.Sprintf("PAG-%04d", p.numero)
}

// NumeroPedido devuelve el pedido asociado.
func (p Pago) NumeroPedido() int {
	return p.numeroPedido
}

// MontoMilesimas devuelve el monto como numero entero.
func (p Pago) MontoMilesimas() int64 {
	return p.monto
}

// Monto devuelve el valor del abono en dolares.
func (p Pago) Monto() float64 {
	return float64(p.monto) / 1000
}

// Fecha devuelve la fecha del pago.
func (p Pago) Fecha() string {
	return p.fecha.Format("02-01-2006")
}

// FormaPago devuelve el medio utilizado.
func (p Pago) FormaPago() string {
	return p.formaPago
}

// Referencia devuelve la referencia del comprobante.
func (p Pago) Referencia() string {
	return p.referencia
}

// Observaciones devuelve las notas adicionales.
func (p Pago) Observaciones() string {
	return p.observaciones
}

// ==================================================
// 5. SETTERS
// ==================================================

// SetFormaPago valida el medio de pago.
// Utiliza un receptor por puntero porque modifica
// los datos del objeto original.
func (p *Pago) SetFormaPago(forma string) error {

	// Los pagos registrados no deben modificarse
	// directamente para conservar el historial.
	if p.numero != 0 {
		return errors.New("el pago ya fue registrado")
	}

	forma = strings.ToLower(strings.TrimSpace(forma))

	switch forma {

	case "efectivo":
		p.formaPago = "Efectivo"

	case "transferencia":
		p.formaPago = "Transferencia"

	case "deposito", "depósito":
		p.formaPago = "Deposito"

	case "otro":
		p.formaPago = "Otro"

	default:
		return errors.New("forma de pago no valida")
	}

	return nil
}

// ==================================================
// 6. METODOS
// ==================================================

// Resumen devuelve una descripcion breve del pago.
// Permite utilizar posteriormente una interfaz comun.
func (p Pago) Resumen() string {

	return fmt.Sprintf(
		"%s | PED-%04d | $%.3f | %s | %s",
		p.CodigoPago(),
		p.numeroPedido,
		p.Monto(),
		p.formaPago,
		p.Fecha(),
	)
}

// MostrarDetalle presenta toda la informacion del pago.
func (p Pago) MostrarDetalle() {

	fmt.Println("\n===== COMPROBANTE DE PAGO =====")

	fmt.Println("Numero de pago:", p.CodigoPago())

	fmt.Printf(
		"Numero de pedido: PED-%04d\n",
		p.numeroPedido,
	)

	fmt.Printf("Valor abonado: $%.3f\n", p.Monto())

	fmt.Println("Fecha de pago:", p.Fecha())
	fmt.Println("Forma de pago:", p.formaPago)

	if p.referencia != "" {
		fmt.Println("Referencia:", p.referencia)
	}

	if p.observaciones != "" {
		fmt.Println("Observaciones:", p.observaciones)
	}
}

// ==================================================
// 7. CALCULOS FINANCIEROS
// ==================================================

// TotalAbonado suma todos los pagos de un pedido.
// Utiliza numeros enteros para mantener la precision.
func TotalAbonado(numeroPedido int) int64 {

	var total int64

	// Recorre el slice de pagos del pedido.
	for _, pago := range registroPagos[numeroPedido] {
		total += pago.MontoMilesimas()
	}

	return total
}

// SaldoPendiente calcula el valor que falta por pagar.
func SaldoPendiente(numeroPedido int) (int64, error) {

	pedido, err := pedidos.ConsultarPedido(numeroPedido)

	if err != nil {
		return 0, err
	}

	// Recupera el importe original del pedido.
	total := pedido.TotalMilesimas()

	// Recupera automaticamente todos los abonos.
	abonos := TotalAbonado(numeroPedido)

	if abonos > total {
		return 0, errors.New("los abonos superan el total del pedido")
	}

	return total - abonos, nil
}

// EstadoPago devuelve el estado financiero del pedido.
func EstadoPago(numeroPedido int) (string, error) {

	pedido, err := pedidos.ConsultarPedido(numeroPedido)

	if err != nil {
		return "", err
	}

	total := pedido.TotalMilesimas()
	abonos := TotalAbonado(numeroPedido)

	if abonos > total {
		return "", errors.New("estado financiero inconsistente")
	}

	if pedido.Estado() == "Cancelado" {
		return "Pedido cancelado", nil
	}

	if abonos == 0 {
		return "Pendiente de pago", nil
	}

	if abonos == total {
		return "Pagado completamente", nil
	}

	return "Abonado parcialmente", nil
}

// EstaPagado comprueba si el pedido esta cancelado
// economicamente, es decir, si no tiene saldo pendiente.
// Esta funcion sera utilizada en el modulo entregas.
func EstaPagado(numeroPedido int) bool {

	estado, err := EstadoPago(numeroPedido)

	return err == nil && estado == "Pagado completamente"
}

// ==================================================
// 8. OPERACIONES DE GESTION
// ==================================================

// RegistrarAbono valida, numera y almacena un pago.
func RegistrarAbono(
	numeroPedido int,
	monto int64,
	formaPago string,
	referencia string,
	observaciones string,
) (*Pago, error) {

	// Primero valida toda la informacion.
	pago, err := NewPago(
		numeroPedido,
		monto,
		formaPago,
		referencia,
		observaciones,
	)

	if err != nil {
		return nil, err
	}

	// Genera el numero solo si el pago es valido.
	ultimoNumeroPago++

	pago.numero = ultimoNumeroPago

	// Agrega el pago al historial del pedido.
	registroPagos[numeroPedido] = append(
		registroPagos[numeroPedido],
		pago,
	)

	return pago, nil
}

// ListarPagos devuelve los abonos asociados a un pedido.
func ListarPagos(numeroPedido int) ([]*Pago, error) {

	// Comprueba que el pedido exista.
	if _, err := pedidos.ConsultarPedido(numeroPedido); err != nil {
		return nil, err
	}

	// Crea una copia del slice para proteger
	// la estructura del registro original.
	lista := append(
		[]*Pago(nil),
		registroPagos[numeroPedido]...,
	)

	return lista, nil
}

// ConsultarPago busca un pago por su numero unico.
func ConsultarPago(numeroPago int) (*Pago, error) {

	for _, lista := range registroPagos {

		for _, pago := range lista {

			if pago.Numero() == numeroPago {
				return pago, nil
			}
		}
	}

	return nil, errors.New("pago no encontrado")
}

// MostrarEstadoCuenta presenta el resumen financiero.
func MostrarEstadoCuenta(numeroPedido int) error {

	pedido, err := pedidos.ConsultarPedido(numeroPedido)

	if err != nil {
		return err
	}

	saldo, err := SaldoPendiente(numeroPedido)

	if err != nil {
		return err
	}

	estado, err := EstadoPago(numeroPedido)

	if err != nil {
		return err
	}

	fmt.Println("\n===== ESTADO DE CUENTA =====")

	fmt.Println("Pedido:", pedido.CodigoPedido())
	fmt.Println("Cliente:", pedido.Cliente())
	fmt.Println("Variedad:", pedido.Variedad())
	fmt.Println("Tipo de planta:", pedido.Tipo())

	if pedido.Tipo() == "Injertada" {
		fmt.Println("Portainjerto:", pedido.Portainjerto())
	}

	fmt.Println("Cantidad solicitada:", pedido.Cantidad())

	fmt.Printf(
		"Valor total del pedido: $%.3f\n",
		pedido.Total(),
	)

	fmt.Printf(
		"Total abonado: $%.3f\n",
		float64(TotalAbonado(numeroPedido))/1000,
	)

	fmt.Printf(
		"Saldo pendiente: $%.3f\n",
		float64(saldo)/1000,
	)

	fmt.Println("Estado financiero:", estado)
	fmt.Println("Estado del pedido:", pedido.Estado())

	return nil
}

// ==================================================
// 9. FUNCIONES DEL AUTONOMO 1
// ==================================================

// ValidarAbono comprueba que un pago sea valido.
func ValidarAbono(monto, saldo float64) bool {

	return monto > 0 &&
		saldo > 0 &&
		monto <= saldo &&
		!math.IsNaN(monto) &&
		!math.IsNaN(saldo) &&
		!math.IsInf(monto, 0) &&
		!math.IsInf(saldo, 0)
}

// CalcularSaldo conserva el calculo de la primera etapa.
func CalcularSaldo(total, abonos float64) float64 {

	saldo := total - abonos

	if saldo < 0 {
		return 0
	}

	return saldo
}

// ConsultarEstadoPago conserva la funcion original.
func ConsultarEstadoPago(total, abonos float64) string {

	if math.IsNaN(total) ||
		math.IsNaN(abonos) ||
		math.IsInf(total, 0) ||
		math.IsInf(abonos, 0) ||
		total <= 0 ||
		abonos < 0 ||
		abonos > total {

		return "Datos de pago no validos"
	}

	if abonos == 0 {
		return "Pendiente de pago"
	}

	if abonos == total {
		return "Pagado completamente"
	}

	return "Abonado parcialmente"
}

// ==================================================
// 10. MENU DE GESTION DE PAGOS
// ==================================================

// GestionarPagos permite registrar y consultar abonos.
func GestionarPagos() {

	lector := bufio.NewScanner(os.Stdin)

	// Funcion auxiliar para leer textos completos.
	leer := func(mensaje string) string {

		fmt.Print(mensaje)

		if lector.Scan() {
			return strings.TrimSpace(lector.Text())
		}

		return ""
	}

	for {

		fmt.Println("\n===== GESTION DE PAGOS =====")
		fmt.Println("1. Registrar nuevo abono")
		fmt.Println("2. Consultar estado de cuenta")
		fmt.Println("3. Consultar historial de pagos")
		fmt.Println("4. Listar pedidos con saldo pendiente")
		fmt.Println("5. Listar pedidos pagados")
		fmt.Println("0. Regresar al menu principal")

		opcion := leer("Seleccione una opcion: ")

		if opcion == "" {
			return
		}

		switch opcion {

		// ==========================================
		// REGISTRAR NUEVO ABONO
		// ==========================================

		case "1":

			numero, err := pedidos.ConvertirNumero(
				leer("Ingrese el numero de pedido: "),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			pedido, err := pedidos.ConsultarPedido(numero)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if pedido.Estado() == "Cancelado" {
				fmt.Println("Error: el pedido esta cancelado.")
				continue
			}

			// Muestra los datos financieros actuales.
			if err := MostrarEstadoCuenta(numero); err != nil {
				fmt.Println("Error:", err)
				continue
			}

			saldo, err := SaldoPendiente(numero)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if saldo == 0 {
				fmt.Println("El pedido ya esta completamente pagado.")
				continue
			}

			// Convierte el monto a milesimas de dolar.
			monto, err := plantas.ConvertirPrecio(
				leer("Ingrese el valor del abono: $"),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if monto <= 0 || monto > saldo {
				fmt.Println("Error: el abono no es valido.")
				continue
			}

			fmt.Println("\n===== FORMAS DE PAGO =====")
			fmt.Println("1. Efectivo")
			fmt.Println("2. Transferencia")
			fmt.Println("3. Deposito")
			fmt.Println("4. Otro")

			var formaPago string

			switch leer("Seleccione la forma de pago: ") {

			case "1":
				formaPago = "Efectivo"

			case "2":
				formaPago = "Transferencia"

			case "3":
				formaPago = "Deposito"

			case "4":
				formaPago = "Otro"

			default:
				fmt.Println("Forma de pago no valida.")
				continue
			}

			var referencia string

			// Solicita una referencia cuando corresponde.
			if formaPago != "Efectivo" {

				referencia = leer(
					"Referencia del comprobante (opcional): ",
				)
			}

			observaciones := leer(
				"Observaciones (Enter para omitir): ",
			)

			// Genera una vista previa del pago.
			fmt.Println("\n===== CONFIRMACION DEL ABONO =====")

			fmt.Println("Pedido:", pedido.CodigoPedido())
			fmt.Println("Cliente:", pedido.Cliente())

			fmt.Printf(
				"Saldo anterior: $%.3f\n",
				float64(saldo)/1000,
			)

			fmt.Printf(
				"Nuevo abono: $%.3f\n",
				float64(monto)/1000,
			)

			fmt.Printf(
				"Saldo resultante: $%.3f\n",
				float64(saldo-monto)/1000,
			)

			fmt.Println("Forma de pago:", formaPago)

			confirmar := strings.ToUpper(
				leer("Confirma el abono? (S/N): "),
			)

			if confirmar != "S" {
				fmt.Println("Operacion no realizada.")
				continue
			}

			// Registra el abono y genera su numero.
			pago, err := RegistrarAbono(
				numero,
				monto,
				formaPago,
				referencia,
				observaciones,
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			fmt.Println("\nAbono registrado correctamente.")

			pago.MostrarDetalle()

			if err := MostrarEstadoCuenta(numero); err != nil {
				fmt.Println("Error:", err)
			}

		// ==========================================
		// CONSULTAR ESTADO DE CUENTA
		// ==========================================

		case "2":

			numero, err := pedidos.ConvertirNumero(
				leer("Ingrese el numero de pedido: "),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if err := MostrarEstadoCuenta(numero); err != nil {
				fmt.Println("Error:", err)
			}

		// ==========================================
		// CONSULTAR HISTORIAL
		// ==========================================

		case "3":

			numero, err := pedidos.ConvertirNumero(
				leer("Ingrese el numero de pedido: "),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			lista, err := ListarPagos(numero)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if len(lista) == 0 {
				fmt.Println("No existen pagos registrados.")
				continue
			}

			fmt.Println("\n===== HISTORIAL DE PAGOS =====")

			for _, pago := range lista {
				fmt.Println(pago.Resumen())
			}

			if err := MostrarEstadoCuenta(numero); err != nil {
				fmt.Println("Error:", err)
			}

		// ==========================================
		// PEDIDOS CON SALDO PENDIENTE
		// ==========================================

		case "4":

			fmt.Println("\n===== PEDIDOS CON SALDO PENDIENTE =====")

			encontrados := false

			var totalPendiente float64

			for _, pedido := range pedidos.ListarPedidos() {

				if pedido.Estado() == "Cancelado" {
					continue
				}

				saldo, err := SaldoPendiente(
					pedido.Numero(),
				)

				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				if saldo > 0 {

					fmt.Printf(
						"%s | %s | %s | Saldo: $%.3f\n",
						pedido.CodigoPedido(),
						pedido.Cliente(),
						pedido.Variedad(),
						float64(saldo)/1000,
					)

					totalPendiente += float64(saldo) / 1000

					encontrados = true
				}
			}

			if !encontrados {
				fmt.Println("No existen pedidos con saldo pendiente.")
			} else {

				fmt.Printf(
					"Total pendiente de cobro: $%.3f\n",
					totalPendiente,
				)
			}

		// ==========================================
		// PEDIDOS COMPLETAMENTE PAGADOS
		// ==========================================

		case "5":

			fmt.Println("\n===== PEDIDOS PAGADOS =====")

			encontrados := false

			for _, pedido := range pedidos.ListarPedidos() {

				if EstaPagado(pedido.Numero()) {

					fmt.Println(pedido.Resumen())

					encontrados = true
				}
			}

			if !encontrados {
				fmt.Println("No existen pedidos completamente pagados.")
			}

		case "0":

			return

		default:

			fmt.Println("Opcion no valida.")
		}
	}
}
