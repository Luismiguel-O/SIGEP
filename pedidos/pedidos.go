package pedidos

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	// Importa los modulos desarrollados anteriormente.
	"sigep/clientes"
	"sigep/plantas"
	"sigep/stock"
)

// ==================================================
// 1. STRUCT PEDIDO
// ==================================================

// Pedido representa una solicitud de plantas realizada
// por un cliente de la pilonera.
type Pedido struct {
	numero            int
	modalidad         string
	numeroLote        int
	cantidadCancelada int
	importeCancelado  int64
	cedula            string
	cliente           string
	codigo            string
	especie           string
	variedad          string
	tipo              string
	portainjerto      string
	cantidad          int
	precio            int64
	total             int64
	fechaRegistro     time.Time
	fechaEntrega      time.Time
	estado            string
	observaciones     string
}

// ==================================================
// 2. ALMACENAMIENTO EN MEMORIA
// ==================================================

// GestorPedidos encapsula los pedidos, su numeración y la coordinación de cancelaciones.
type GestorPedidos struct {
	clientes *clientes.GestorClientes
	plantas  *plantas.GestorPlantas
	stock    *stock.GestorStock

	registroPedidos        map[int]*Pedido
	ultimoNumero           int
	coordinadorCancelacion func(*Pedido) (int, error)
}

// NewGestorPedidos crea un registro independiente de pedidos.
func NewGestorPedidos(clientes *clientes.GestorClientes, plantas *plantas.GestorPlantas, stock *stock.GestorStock) *GestorPedidos {
	return &GestorPedidos{clientes: clientes, plantas: plantas, stock: stock, registroPedidos: make(map[int]*Pedido)}
}

// ==================================================
// 3. CONSTRUCTOR
// ==================================================

// NewPedido crea un pedido y valida sus datos.
// El precio se expresa en milesimas de dolar.
func (g *GestorPedidos) NewPedido(
	cedula string,
	codigo string,
	cantidad int,
	precio int64,
	fechaEntrega string,
	observaciones string,
) (*Pedido, error) {

	// Busca al cliente dentro del modulo clientes.
	cliente, err := g.clientes.ConsultarCliente(cedula)

	if err != nil {
		return nil, fmt.Errorf("cliente: %w", err)
	}

	// Busca el producto dentro del catalogo.
	producto, err := g.plantas.ConsultarPlanta(codigo)

	if err != nil {
		return nil, fmt.Errorf("producto: %w", err)
	}

	// Valida la cantidad solicitada.
	if cantidad <= 0 {
		return nil, errors.New("la cantidad debe ser mayor que cero")
	}

	// Valida el precio acordado.
	if precio <= 0 {
		return nil, errors.New("el precio debe ser mayor que cero")
	}

	// Evita desbordamientos al calcular el importe.
	const maximo int64 = 9223372036854775807

	if int64(cantidad) > maximo/precio {
		return nil, errors.New("el importe supera el rango permitido")
	}

	// Obtiene automaticamente la fecha del sistema.
	ahora := time.Now()

	// Crea el pedido con los datos recuperados.
	pedido := &Pedido{
		modalidad:     "Produccion",
		cedula:        cliente.Cedula(),
		cliente:       cliente.Nombre(),
		codigo:        producto.Codigo(),
		especie:       producto.Nombre(),
		variedad:      producto.Variedad(),
		tipo:          "Franca",
		cantidad:      cantidad,
		precio:        precio,
		total:         int64(cantidad) * precio,
		fechaRegistro: ahora,
		estado:        "Pendiente",
		observaciones: strings.TrimSpace(observaciones),
	}

	// Si el producto es injertado, recupera
	// tambien la informacion del portainjerto.
	if injerto, ok := producto.(*plantas.PlantaInjertada); ok {

		pedido.tipo = "Injertada"
		pedido.portainjerto = injerto.Portainjerto()
	}

	// Valida la fecha de entrega mediante un setter.
	if err := pedido.SetFechaEntrega(fechaEntrega); err != nil {
		return nil, err
	}

	return pedido, nil
}

// ==================================================
// 4. GETTERS
// ==================================================

// Numero devuelve el identificador numerico.
func (p Pedido) Numero() int {
	return p.numero
}

// CodigoPedido devuelve el identificador formateado.
func (p Pedido) CodigoPedido() string {
	return fmt.Sprintf("PED-%04d", p.numero)
}

// Cedula devuelve la identificacion del cliente.
func (p Pedido) Cedula() string {
	return p.cedula
}

// Cliente devuelve el nombre registrado del cliente.
func (p Pedido) Cliente() string {
	return p.cliente
}

// CodigoProducto devuelve el codigo del producto.
func (p Pedido) CodigoProducto() string {
	return p.codigo
}

// Especie devuelve la especie solicitada.
func (p Pedido) Especie() string {
	return p.especie
}

// Variedad devuelve la variedad solicitada.
func (p Pedido) Variedad() string {
	return p.variedad
}

// Tipo devuelve si la planta es franca o injertada.
func (p Pedido) Tipo() string {
	return p.tipo
}

// Portainjerto devuelve el portainjerto seleccionado.
func (p Pedido) Portainjerto() string {
	return p.portainjerto
}

// Cantidad devuelve el numero de plantas solicitadas.
func (p Pedido) Cantidad() int {
	return p.cantidad
}

// PrecioMilesimas devuelve el precio entero.
func (p Pedido) PrecioMilesimas() int64 {
	return p.precio
}

// PrecioUnitario devuelve el precio en dolares.
func (p Pedido) PrecioUnitario() float64 {
	return float64(p.precio) / 1000
}

// TotalMilesimas devuelve el importe entero.
// Sera utilizado posteriormente en el modulo pagos.
func (p Pedido) TotalMilesimas() int64 {
	return p.total
}

// Total devuelve el importe en dolares.
func (p Pedido) Total() float64 {
	return float64(p.total) / 1000
}

// FechaRegistro devuelve la fecha de creacion.
func (p Pedido) FechaRegistro() string {
	return p.fechaRegistro.Format("02-01-2006")
}

// FechaEntrega devuelve la fecha programada.
func (p Pedido) FechaEntrega() string {
	return p.fechaEntrega.Format("02-01-2006")
}

// Estado devuelve el estado actual del pedido.
func (p Pedido) Estado() string {
	return p.estado
}

// Observaciones devuelve las notas adicionales.
func (p Pedido) Observaciones() string {
	return p.observaciones
}

// ==================================================
// 5. SETTERS
// ==================================================

// SetFechaEntrega modifica y valida la fecha de entrega.
func (p *Pedido) SetFechaEntrega(fecha string) error {

	// Impide modificar pedidos cancelados o entregados.
	if p.estado == "Cancelado" || p.estado == "Entregado" {
		return errors.New("el pedido ya se encuentra cerrado")
	}

	// Convierte el texto en una fecha real.
	nuevaFecha, err := time.ParseInLocation(
		"02-01-2006",
		strings.TrimSpace(fecha),
		time.Local,
	)

	if err != nil {
		return errors.New("fecha no valida, utilice DD-MM-AAAA")
	}

	// Obtiene la fecha actual sin considerar la hora.
	ahora := time.Now()

	hoy := time.Date(
		ahora.Year(),
		ahora.Month(),
		ahora.Day(),
		0, 0, 0, 0,
		time.Local,
	)

	// Evita programar entregas en fechas pasadas.
	if nuevaFecha.Before(hoy) {
		return errors.New("la fecha de entrega no puede ser anterior a hoy")
	}

	p.fechaEntrega = nuevaFecha

	return nil
}

// SetObservaciones modifica las notas del pedido.
func (p *Pedido) SetObservaciones(observaciones string) error {

	if p.estado == "Cancelado" || p.estado == "Entregado" {
		return errors.New("el pedido ya se encuentra cerrado")
	}

	p.observaciones = strings.TrimSpace(observaciones)

	return nil
}

// SetEstado controla los cambios de estado del pedido.
// SetEstado controla las transiciones permitidas del pedido.
// Utiliza un receptor por puntero para modificar el objeto original.
func (p *Pedido) SetEstado(estado string) error {

	switch p.estado {

	case "Pendiente":

		if estado != "En produccion" {
			return errors.New("cambio de estado no permitido")
		}

	case "En produccion":
		if estado != "Listo para entrega" {
			return errors.New("cambio de estado no permitido")
		}

	case "Listo para entrega":
		// Permite realizar una entrega parcial o completa.
		if estado != "Entregado parcialmente" && estado != "Entregado" {
			return errors.New("cambio de estado no permitido")
		}

	case "Entregado parcialmente":
		// Permite continuar entregando hasta completar el pedido.
		if estado != "Entregado parcialmente" && estado != "Entregado" {
			return errors.New("cambio de estado no permitido")
		}

	default:
		return errors.New("el pedido ya se encuentra cerrado")
	}

	p.estado = estado

	return nil
}

// ==================================================
// 6. METODOS DEL PEDIDO
// ==================================================

// Resumen devuelve una descripcion breve del pedido.
func (p Pedido) Resumen() string {

	return fmt.Sprintf(
		"%s | %s | %s | %s | %d plantas | $%.3f | %s",
		p.CodigoPedido(),
		p.cliente,
		p.variedad,
		p.tipo,
		p.cantidad,
		p.Total(),
		p.EstadoVisible(),
	)
}

// EstadoVisible distingue el cierre total del cierre del saldo sin cambiar
// el estado interno utilizado por los otros paquetes.
func (p Pedido) EstadoVisible() string {
	if p.estado == "Cancelado" && p.cantidadCancelada < p.cantidad {
		return "Cancelado parcialmente (saldo cancelado)"
	}
	return p.estado
}

// MostrarDetalle presenta toda la informacion del pedido.
func (p Pedido) MostrarDetalle() {

	fmt.Println("\n===== DETALLE DEL PEDIDO =====")

	fmt.Println("Numero de pedido:", p.CodigoPedido())
	fmt.Println("Cliente:", p.cliente)
	fmt.Println("Cedula:", p.cedula)
	fmt.Println("Codigo del producto:", p.codigo)
	fmt.Println("Especie:", p.especie)
	fmt.Println("Variedad:", p.variedad)
	fmt.Println("Tipo de planta:", p.tipo)

	// Solo muestra el portainjerto cuando corresponde.
	if p.tipo == "Injertada" {
		fmt.Println("Portainjerto:", p.portainjerto)
	}

	fmt.Println("Modalidad:", p.modalidad)
	if p.numeroLote != 0 {
		fmt.Printf("Lote: STK-%04d\n", p.numeroLote)
	}
	fmt.Println("Cantidad solicitada:", p.cantidad)
	fmt.Printf("Precio unitario: $%.3f\n", p.PrecioUnitario())
	fmt.Printf("Importe original: $%.3f\n", p.Total())
	fmt.Println("Fecha de registro:", p.FechaRegistro())
	fmt.Println("Fecha de entrega:", p.FechaEntrega())
	fmt.Println("Estado:", p.EstadoVisible())
	if p.estado == "Cancelado" {
		fmt.Println("Cantidad cancelada:", p.cantidadCancelada)
		fmt.Printf("Importe cancelado: $%.3f\n", float64(p.importeCancelado)/1000)
		fmt.Printf("Importe exigible: $%.3f\n", float64(p.ImporteExigible())/1000)
	}

	if p.observaciones != "" {
		fmt.Println("Observaciones:", p.observaciones)
	}
}

// ==================================================
// 7. OPERACIONES DE GESTION
// ==================================================

// RegistrarPedido valida, numera y almacena un pedido.
func (g *GestorPedidos) RegistrarPedido(
	cedula string,
	codigo string,
	cantidad int,
	precio int64,
	fechaEntrega string,
	observaciones string,
) (*Pedido, error) {

	// Primero valida todos los datos.
	pedido, err := g.NewPedido(
		cedula,
		codigo,
		cantidad,
		precio,
		fechaEntrega,
		observaciones,
	)

	if err != nil {
		return nil, err
	}

	// Solo genera un numero cuando el pedido es valido.
	g.ultimoNumero++

	pedido.numero = g.ultimoNumero

	// Almacena el pedido utilizando su numero como clave.
	g.registroPedidos[pedido.numero] = pedido

	return pedido, nil
}

// Modalidad distingue pedidos de produccion y de inventario.
func (p Pedido) Modalidad() string { return p.modalidad }

// NumeroLote identifica el lote elegido; cero indica produccion.
func (p Pedido) NumeroLote() int { return p.numeroLote }

// RegistrarPedidoStock valida el pedido antes de reservar plantas.
// Solo consume el numero consecutivo si la reserva es exitosa.
func (g *GestorPedidos) RegistrarPedidoStock(cedula, codigo string, cantidad int, precio int64, fechaEntrega, observaciones string, numeroLote int) (*Pedido, error) {
	pedido, err := g.NewPedido(cedula, codigo, cantidad, precio, fechaEntrega, observaciones)
	if err != nil {
		return nil, err
	}
	lote, err := g.stock.ConsultarLote(numeroLote)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(lote.Codigo(), pedido.codigo) {
		return nil, errors.New("el lote no corresponde al producto solicitado")
	}
	pedido.numero = g.ultimoNumero + 1
	if err := g.stock.ReservarStock(numeroLote, cantidad, pedido.CodigoPedido()); err != nil {
		return nil, err
	}
	pedido.modalidad = "Stock"
	pedido.numeroLote = numeroLote
	// El lote reservado ya esta listo para entregar.
	pedido.estado = "Listo para entrega"
	g.ultimoNumero++
	g.registroPedidos[pedido.numero] = pedido
	return pedido, nil
}

// ConsultarPedido busca un pedido por su numero.
func (g *GestorPedidos) ConsultarPedido(numero int) (*Pedido, error) {

	pedido, existe := g.registroPedidos[numero]

	if !existe {
		return nil, errors.New("pedido no encontrado")
	}

	return pedido, nil
}

// ListarPedidos devuelve un slice ordenado de pedidos.
func (g *GestorPedidos) ListarPedidos() []*Pedido {

	lista := make([]*Pedido, 0, len(g.registroPedidos))

	for _, pedido := range g.registroPedidos {
		lista = append(lista, pedido)
	}

	// Ordena los pedidos por su numero.
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].Numero() < lista[j].Numero()
	})

	return lista
}

// ListarPedidosCliente devuelve los pedidos de un cliente.
func (g *GestorPedidos) ListarPedidosCliente(cedula string) []*Pedido {

	cedula = strings.TrimSpace(cedula)

	lista := make([]*Pedido, 0)

	for _, pedido := range g.ListarPedidos() {

		if pedido.Cedula() == cedula {
			lista = append(lista, pedido)
		}
	}

	return lista
}

// ActualizarPedido modifica la fecha y las observaciones.
func (g *GestorPedidos) ActualizarPedido(
	numero int,
	fechaEntrega string,
	observaciones string,
) error {

	pedido, err := g.ConsultarPedido(numero)

	if err != nil {
		return err
	}

	// Utiliza una copia para evitar cambios parciales.
	copia := *pedido

	if err := copia.SetFechaEntrega(fechaEntrega); err != nil {
		return err
	}

	if err := copia.SetObservaciones(observaciones); err != nil {
		return err
	}

	*pedido = copia

	return nil
}

// El coordinador se registra desde entregas para evitar importaciones circulares.

// ConfigurarCancelacion conecta las operaciones de inventario y entregas.
func (g *GestorPedidos) ConfigurarCancelacion(f func(*Pedido) (int, error)) {
	g.coordinadorCancelacion = f
}

// ImporteExigible conserva el valor original y descuenta lo cancelado.
func (p Pedido) ImporteExigible() int64 { return p.total - p.importeCancelado }

// CantidadCancelada devuelve las plantas contratadas que no se entregaran.
func (p Pedido) CantidadCancelada() int { return p.cantidadCancelada }

// CancelarPedido cierra las entregas pendientes sin borrar el historial.
func (g *GestorPedidos) CancelarPedido(numero int) error {
	p, err := g.ConsultarPedido(numero)
	if err != nil {
		return err
	}
	if p.estado == "Cancelado" || p.estado == "Entregado" {
		return errors.New("el pedido ya esta cerrado")
	}
	if g.coordinadorCancelacion == nil {
		return errors.New("coordinador de cancelacion no configurado")
	}
	entregadas, err := g.coordinadorCancelacion(p)
	if err != nil {
		return err
	}
	p.cantidadCancelada = p.cantidad - entregadas
	p.importeCancelado = int64(p.cantidadCancelada) * p.precio
	p.estado = "Cancelado"
	return nil
}

// ==================================================
// 8. FUNCIONES AUXILIARES
// ==================================================

// ConvertirNumero permite consultar utilizando
// el numero 1 o el codigo completo PED-0001.
func ConvertirNumero(texto string) (int, error) {

	texto = strings.ToUpper(strings.TrimSpace(texto))

	texto = strings.TrimPrefix(texto, "PED-")

	numero, err := strconv.Atoi(texto)

	if err != nil || numero <= 0 {
		return 0, errors.New("numero de pedido no valido")
	}

	return numero, nil
}

// ValidarPedido conserva la funcion de la primera etapa.
func ValidarPedido(cantidad int, precio float64) bool {

	return cantidad > 0 &&
		precio > 0 &&
		!math.IsNaN(precio) &&
		!math.IsInf(precio, 0)
}

// CalcularTotalPedido conserva el calculo del Autonomo 1.
func CalcularTotalPedido(cantidad int, precio float64) float64 {

	return float64(cantidad) * precio
}

// ==================================================
// 9. MENU DE GESTION DE PEDIDOS
// ==================================================

// GestionarPedidos permite registrar y consultar pedidos.
func (g *GestorPedidos) GestionarPedidos() {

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

		fmt.Println("\n===== GESTION DE PEDIDOS =====")
		fmt.Println("1. Registrar nuevo pedido")
		fmt.Println("2. Consultar pedido")
		fmt.Println("3. Listar todos los pedidos")
		fmt.Println("4. Consultar pedidos por cliente")
		fmt.Println("5. Actualizar pedido")
		fmt.Println("6. Cancelar pedido")
		fmt.Println("0. Regresar al menu principal")

		opcion := leer("Seleccione una opcion: ")

		if opcion == "" {
			return
		}

		switch opcion {

		case "1":

			fmt.Println("\n===== NUEVO PEDIDO =====")

			// Busca al cliente mediante su cedula.
			cedula := leer("Ingrese la cedula del cliente: ")

			cliente, err := g.clientes.ConsultarCliente(cedula)

			// Si el cliente no existe, permite registrarlo
			// directamente desde el modulo de pedidos.
			if err != nil {

				fmt.Println("\nEl cliente no se encuentra registrado.")

				respuesta := strings.ToUpper(
					leer("Desea registrar un nuevo cliente? (S/N): "),
				)

				// Si el usuario no desea registrarlo,
				// regresa al menu de pedidos.
				if respuesta != "S" {
					fmt.Println("Registro del pedido no realizado.")
					continue
				}

				fmt.Println("\n===== REGISTRO DE NUEVO CLIENTE =====")

				// Reutiliza la cedula ingresada anteriormente.
				fmt.Println("Cedula:", cedula)

				// Solicita los datos restantes del cliente.
				nombre := leer("Ingrese el nombre completo: ")
				telefono := leer("Ingrese el telefono: ")

				// Reutiliza la funcion del modulo clientes.
				// No es necesario duplicar la logica de registro.
				err = g.clientes.RegistrarCliente(
					nombre,
					cedula,
					telefono,
				)

				// Comprueba que el registro sea correcto.
				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				fmt.Println("Cliente registrado correctamente.")

				// Recupera el cliente recien registrado.
				cliente, err = g.clientes.ConsultarCliente(cedula)

				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				fmt.Println("\n===== CONTINUACION DEL PEDIDO =====")
			}

			// Continua normalmente con el registro del pedido.
			fmt.Println("Cliente encontrado:", cliente.Nombre())

			// Busca el producto seleccionado.
			codigo := leer("Ingrese el codigo del producto: ")

			producto, err := g.plantas.ConsultarPlanta(codigo)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			fmt.Println("Producto encontrado:")
			plantas.MostrarProducto(producto)

			// El usuario elige la modalidad y, si corresponde, el lote exacto.
			modalidad := leer("Modalidad (1. Produccion / 2. Stock): ")
			numeroLote := 0
			if modalidad == "2" {
				g.stock.MostrarPorProducto(producto.Codigo())
				if g.stock.CantidadDisponible(producto.Codigo()) == 0 {
					continue
				}
				texto := strings.TrimPrefix(strings.ToUpper(leer("Seleccione el lote (STK-0001 o 1): ")), "STK-")
				numeroLote, err = strconv.Atoi(texto)
				if err != nil || numeroLote <= 0 {
					fmt.Println("Lote no valido.")
					continue
				}
				lote, err := g.stock.ConsultarLote(numeroLote)
				if err != nil || !strings.EqualFold(lote.Codigo(), producto.Codigo()) || lote.Estado() != "Disponible" {
					fmt.Println("Lote no disponible para este producto.")
					continue
				}
			} else if modalidad != "1" {
				fmt.Println("Modalidad no valida.")
				continue
			}

			// Solicita la cantidad de plantas.
			cantidad, err := strconv.Atoi(
				leer("Ingrese la cantidad solicitada: "),
			)

			if err != nil || cantidad <= 0 {
				fmt.Println("Error: cantidad no valida.")
				continue
			}

			if numeroLote != 0 {
				lote, _ := g.stock.ConsultarLote(numeroLote)
				if cantidad > lote.Cantidad() {
					fmt.Println("Stock insuficiente en el lote elegido.")
					continue
				}
			}
			// Recupera automaticamente el precio del catalogo.
			precio := producto.PrecioMilesimas()

			fmt.Printf(
				"Precio del catalogo: $%.3f\n",
				producto.PrecioUnitario(),
			)

			// Permite acordar un precio diferente
			// sin modificar el catalogo general.
			respuesta := strings.ToUpper(
				leer("Desea acordar otro precio? (S/N): "),
			)

			if respuesta == "S" {

				precio, err = plantas.ConvertirPrecio(
					leer("Ingrese el precio acordado: "),
				)

				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

			} else if respuesta != "N" {

				fmt.Println("Error: ingrese S o N.")
				continue
			}

			fecha := leer("Fecha de entrega (DD-MM-AAAA): ")

			observaciones := leer(
				"Observaciones (Enter para omitir): ",
			)

			// Crea una vista previa sin consumir
			// todavia un numero de pedido.
			vistaPrevia, err := g.NewPedido(
				cedula,
				codigo,
				cantidad,
				precio,
				fecha,
				observaciones,
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			fmt.Println("\n===== CONFIRMACION DEL PEDIDO =====")
			fmt.Println("Cliente:", vistaPrevia.Cliente())
			fmt.Println("Variedad:", vistaPrevia.Variedad())
			fmt.Println("Tipo:", vistaPrevia.Tipo())

			if vistaPrevia.Tipo() == "Injertada" {
				fmt.Println(
					"Portainjerto:",
					vistaPrevia.Portainjerto(),
				)
			}

			fmt.Println("Cantidad:", vistaPrevia.Cantidad())
			if numeroLote != 0 {
				fmt.Printf("Lote seleccionado: STK-%04d\n", numeroLote)
			}

			fmt.Printf(
				"Precio unitario: $%.3f\n",
				vistaPrevia.PrecioUnitario(),
			)

			fmt.Printf(
				"Valor total: $%.3f\n",
				vistaPrevia.Total(),
			)

			fmt.Println("Fecha de entrega:", vistaPrevia.FechaEntrega())

			confirmar := strings.ToUpper(
				leer("Confirma el pedido? (S/N): "),
			)

			if confirmar != "S" {
				fmt.Println("Registro no realizado.")
				continue
			}

			// Registra y genera automaticamente el numero.
			var pedido *Pedido
			if numeroLote != 0 {
				pedido, err = g.RegistrarPedidoStock(cedula, codigo, cantidad, precio, fecha, observaciones, numeroLote)
			} else {
				pedido, err = g.RegistrarPedido(cedula, codigo, cantidad, precio, fecha, observaciones)
			}

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			fmt.Println("\nPedido registrado correctamente.")

			pedido.MostrarDetalle()

		case "2":

			numero, err := ConvertirNumero(
				leer("Ingrese el numero de pedido: "),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			pedido, err := g.ConsultarPedido(numero)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				pedido.MostrarDetalle()
			}

		case "3":

			lista := g.ListarPedidos()

			if len(lista) == 0 {
				fmt.Println("No existen pedidos registrados.")
				continue
			}

			fmt.Println("\n===== LISTADO DE PEDIDOS =====")

			for _, pedido := range lista {
				fmt.Println(pedido.Resumen())
			}

		case "4":

			cedula := leer("Ingrese la cedula del cliente: ")

			lista := g.ListarPedidosCliente(cedula)

			if len(lista) == 0 {
				fmt.Println("No existen pedidos para este cliente.")
				continue
			}

			fmt.Println("\n===== PEDIDOS DEL CLIENTE =====")

			for _, pedido := range lista {
				fmt.Println(pedido.Resumen())
			}

		case "5":

			numero, err := ConvertirNumero(
				leer("Ingrese el numero de pedido: "),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			fecha := leer("Nueva fecha de entrega (DD-MM-AAAA): ")

			observaciones := leer("Nuevas observaciones: ")

			err = g.ActualizarPedido(
				numero,
				fecha,
				observaciones,
			)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Pedido actualizado correctamente.")
			}

		case "6":

			numero, err := ConvertirNumero(
				leer("Ingrese el numero de pedido: "),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			pedido, err := g.ConsultarPedido(numero)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			pedido.MostrarDetalle()

			confirmar := strings.ToUpper(
				leer("Confirma la cancelacion? (S/N): "),
			)

			if confirmar != "S" {
				fmt.Println("Operacion no realizada.")
				continue
			}

			err = g.CancelarPedido(numero)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Pedido cancelado correctamente.")
			}

		case "0":

			return

		default:

			fmt.Println("Opcion no valida.")
		}
	}
}
