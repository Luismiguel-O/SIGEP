package stock

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// =====================================================
// 1. ESTRUCTURAS Y COLECCIONES
// =====================================================

// LoteStock representa un conjunto de plantas de una
// misma variedad destinadas al inventario comercial.
//
// Los atributos son privados para garantizar
// el encapsulamiento de la informacion.
type LoteStock struct {
	numero       int
	codigo       string
	variedad     string
	tipo         string
	portainjerto string
	cantidad     int
	estado       string
	origen       string
	fecha        time.Time
}

// Movimiento representa una operacion realizada
// sobre un lote del inventario.
//
// Permite conservar el historial de ingresos,
// reservas, entregas, liberaciones y ajustes.
type Movimiento struct {
	lote     int
	tipo     string
	cantidad int
	motivo   string
	fecha    time.Time
}

// El map permite localizar rapidamente los lotes
// mediante su numero de identificacion.
// GestorStock encapsula los lotes, movimientos y numeracion del inventario.
type GestorStock struct {
	registroStock map[int]*LoteStock
	movimientos   []Movimiento
	ultimoNumero  int
}

// NewGestorStock crea un inventario independiente y vacio.
func NewGestorStock() *GestorStock {
	return &GestorStock{registroStock: make(map[int]*LoteStock)}
}

// =====================================================
// 2. CONSTRUCTOR
// =====================================================

// NewLoteStock construye un lote de plantas y valida
// sus datos antes de permitir su registro.
func NewLoteStock(
	codigo, variedad, tipo, portainjerto string,
	cantidad int,
	estado, origen string,
) (*LoteStock, error) {

	codigo = strings.TrimSpace(codigo)
	variedad = strings.TrimSpace(variedad)
	tipo = strings.TrimSpace(tipo)
	portainjerto = strings.TrimSpace(portainjerto)
	origen = strings.TrimSpace(origen)

	if codigo == "" {
		return nil, errors.New("el codigo del producto es obligatorio")
	}

	if variedad == "" {
		return nil, errors.New("la variedad es obligatoria")
	}

	if tipo == "" {
		return nil, errors.New("el tipo de planta es obligatorio")
	}

	if origen == "" {
		return nil, errors.New("el origen del lote es obligatorio")
	}

	if cantidad <= 0 {
		return nil, errors.New("la cantidad debe ser mayor a cero")
	}

	lote := &LoteStock{
		codigo:       codigo,
		variedad:     variedad,
		tipo:         tipo,
		portainjerto: portainjerto,
		cantidad:     cantidad,
		origen:       origen,
		fecha:        time.Now(),
	}

	if err := lote.SetEstado(estado); err != nil {
		return nil, err
	}

	return lote, nil
}

// =====================================================
// 3. GETTERS
// =====================================================

// Los getters utilizan receptores por valor porque
// solamente consultan informacion del lote.

// Numero devuelve el identificador numerico.
func (l LoteStock) Numero() int {
	return l.numero
}

// CodigoLote devuelve el codigo comercial del lote.
func (l LoteStock) CodigoLote() string {
	return fmt.Sprintf("STK-%04d", l.numero)
}

// Codigo devuelve el codigo del producto.
func (l LoteStock) Codigo() string {
	return l.codigo
}

// Variedad devuelve la variedad de la planta.
func (l LoteStock) Variedad() string {
	return l.variedad
}

// Tipo devuelve el tipo de planta.
func (l LoteStock) Tipo() string {
	return l.tipo
}

// Portainjerto devuelve el portainjerto utilizado.
func (l LoteStock) Portainjerto() string {
	return l.portainjerto
}

// Cantidad devuelve la cantidad actual del lote.
// Si esta disponible, representa las plantas libres
// que todavia pueden reservarse.
func (l LoteStock) Cantidad() int {
	return l.cantidad
}

// Estado devuelve el estado actual del lote.
func (l LoteStock) Estado() string {
	return l.estado
}

// Origen devuelve la procedencia de las plantas.
func (l LoteStock) Origen() string {
	return l.origen
}

// Fecha devuelve la fecha de ingreso al inventario.
func (l LoteStock) Fecha() string {
	return l.fecha.Format("02-01-2006")
}

// =====================================================
// 4. SETTERS Y METODOS
// =====================================================

// SetEstado utiliza un receptor por puntero porque
// modifica directamente el objeto original.
//
// Las validaciones impiden transiciones incorrectas.
func (l *LoteStock) SetEstado(estado string) error {

	estado = strings.TrimSpace(estado)

	switch estado {

	case "En germinacion":
	case "En crecimiento":
	case "Disponible":

	default:
		return errors.New("estado de stock no valido")
	}

	if l.estado == "Disponible" && estado != "Disponible" {
		return errors.New("el lote ya se encuentra disponible")
	}

	if l.estado == "En crecimiento" && estado == "En germinacion" {
		return errors.New("transicion de estado no permitida")
	}

	// Un lote registrado que se encuentra en produccion
	// debe confirmar su cantidad real antes de venderse.
	if l.numero != 0 &&
		l.estado != "Disponible" &&
		estado == "Disponible" {

		return errors.New("debe confirmar la cantidad real del lote")
	}

	l.estado = estado

	return nil
}

// Resumen devuelve una representacion resumida del lote.
//
// Este metodo permite que LoteStock implemente
// implicitamente la interfaz Resumible del main.
func (l LoteStock) Resumen() string {

	portainjerto := l.portainjerto

	if portainjerto == "" {
		portainjerto = "No aplica"
	}

	return fmt.Sprintf(
		"%s | Producto: %s | %s | %s | Portainjerto: %s | %d plantas | %s | Origen: %s",
		l.CodigoLote(),
		l.codigo,
		l.variedad,
		l.tipo,
		portainjerto,
		l.cantidad,
		l.estado,
		l.origen,
	)
}

// MostrarDetalle presenta toda la informacion del lote.
func (l LoteStock) MostrarDetalle() {

	fmt.Println("\n===== DETALLE DEL LOTE =====")
	fmt.Println("Codigo del lote:", l.CodigoLote())
	fmt.Println("Codigo del producto:", l.codigo)
	fmt.Println("Variedad:", l.variedad)
	fmt.Println("Tipo:", l.tipo)

	if l.portainjerto != "" {
		fmt.Println("Portainjerto:", l.portainjerto)
	}

	fmt.Println("Cantidad actual:", l.cantidad)
	fmt.Println("Estado:", l.estado)
	fmt.Println("Origen:", l.origen)
	fmt.Println("Fecha de ingreso:", l.Fecha())
}

// =====================================================
// 5. REGISTRO DE INGRESOS
// =====================================================

// RegistrarIngreso incorpora un nuevo lote al inventario.
//
// Las plantas pueden proceder de:
// - Pedidos cancelados.
// - Excedentes de produccion.
// - Plantas sobrantes de entregas parciales.
//
// Si el estado es Disponible, la cantidad ingresada
// debe corresponder a plantas verificadas fisicamente.
func (g *GestorStock) RegistrarIngreso(
	codigo, variedad, tipo, portainjerto string,
	cantidad int,
	estado, origen string,
) (*LoteStock, error) {

	lote, err := NewLoteStock(
		codigo,
		variedad,
		tipo,
		portainjerto,
		cantidad,
		estado,
		origen,
	)

	if err != nil {
		return nil, err
	}

	// El contador aumenta solamente despues
	// de validar correctamente los datos.
	g.ultimoNumero++

	lote.numero = g.ultimoNumero

	g.registroStock[lote.numero] = lote

	g.movimientos = append(g.movimientos, Movimiento{
		lote:     lote.numero,
		tipo:     "Ingreso",
		cantidad: cantidad,
		motivo:   origen,
		fecha:    time.Now(),
	})

	return lote, nil
}

// =====================================================
// 6. CONSULTAS DEL INVENTARIO
// =====================================================

// ConsultarLote recupera un lote mediante su numero.
func (g *GestorStock) ConsultarLote(numero int) (*LoteStock, error) {

	lote, existe := g.registroStock[numero]

	if !existe {
		return nil, errors.New("lote de stock no encontrado")
	}

	return lote, nil
}

// ListarStock devuelve todos los lotes registrados.
//
// Se ordenan por numero exclusivamente para facilitar
// su visualizacion, no para determinar su venta.
func (g *GestorStock) ListarStock() []*LoteStock {

	var lista []*LoteStock

	for _, lote := range g.registroStock {
		lista = append(lista, lote)
	}

	sort.Slice(lista, func(i, j int) bool {
		return lista[i].numero < lista[j].numero
	})

	return lista
}

// ListarDisponibles devuelve los lotes que contienen
// plantas listas para comercializarse.
func (g *GestorStock) ListarDisponibles() []*LoteStock {

	var lista []*LoteStock

	for _, lote := range g.ListarStock() {

		if lote.estado == "Disponible" &&
			lote.cantidad > 0 {

			lista = append(lista, lote)
		}
	}

	return lista
}

// ListarPorProducto permite consultar los lotes
// disponibles de un producto especifico.
//
// El cliente puede elegir cualquier lote disponible,
// independientemente de su antiguedad.
func (g *GestorStock) ListarPorProducto(codigo string) []*LoteStock {

	codigo = strings.ToUpper(strings.TrimSpace(codigo))

	var lista []*LoteStock

	for _, lote := range g.ListarDisponibles() {

		if strings.EqualFold(lote.codigo, codigo) {
			lista = append(lista, lote)
		}
	}

	return lista
}

// CantidadDisponible calcula la cantidad total de
// plantas disponibles de un mismo producto.
//
// No incluye plantas en germinacion, crecimiento
// ni plantas previamente reservadas.
func (g *GestorStock) CantidadDisponible(codigo string) int {

	total := 0

	for _, lote := range g.ListarPorProducto(codigo) {
		total += lote.cantidad
	}

	return total
}

// =====================================================
// 7. CONTROL DE PRODUCCION DESTINADA AL STOCK
// =====================================================

// ConfirmarDisponibilidad registra la cantidad real
// obtenida de un lote que estaba en produccion.
//
// La cantidad estimada se reemplaza por la cantidad
// real antes de habilitar las plantas para la venta.
func (g *GestorStock) ConfirmarDisponibilidad(numero, cantidadReal int) error {

	lote, err := g.ConsultarLote(numero)

	if err != nil {
		return err
	}

	if lote.estado == "Disponible" {
		return errors.New("el lote ya fue confirmado")
	}

	if cantidadReal < 0 {
		return errors.New("la cantidad no puede ser negativa")
	}

	diferencia := cantidadReal - lote.cantidad

	lote.cantidad = cantidadReal
	lote.estado = "Disponible"

	g.movimientos = append(g.movimientos, Movimiento{
		lote:     numero,
		tipo:     "Ajuste de produccion",
		cantidad: diferencia,
		motivo:   "Confirmacion de cantidad real",
		fecha:    time.Now(),
	})

	return nil
}

// =====================================================
// 8. RESERVAS DE STOCK
// =====================================================

// ReservarStock permite reservar plantas de un lote
// seleccionado manualmente por el cliente.
//
// No se aplica un orden obligatorio por antiguedad.
//
// Las plantas se descuentan de la cantidad disponible
// para impedir que sean vendidas a otro cliente.
func (g *GestorStock) ReservarStock(
	numeroLote, cantidad int,
	pedido string,
) error {

	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a cero")
	}

	pedido = strings.TrimSpace(pedido)

	if pedido == "" {
		return errors.New("debe indicar el pedido asociado")
	}

	lote, err := g.ConsultarLote(numeroLote)

	if err != nil {
		return err
	}

	if lote.estado != "Disponible" {
		return errors.New("el lote no esta disponible para venta")
	}

	if cantidad > lote.cantidad {

		return fmt.Errorf(
			"stock insuficiente: existen %d plantas disponibles",
			lote.cantidad,
		)
	}

	// Se descuenta exclusivamente del lote seleccionado.
	lote.cantidad -= cantidad

	g.movimientos = append(g.movimientos, Movimiento{
		lote:     numeroLote,
		tipo:     "Reserva",
		cantidad: cantidad,
		motivo:   pedido,
		fecha:    time.Now(),
	})

	return nil
}

// CantidadReservada calcula las plantas que permanecen
// reservadas para un pedido dentro de un lote.
//
// Se descuentan las entregas y liberaciones anteriores
// para impedir operaciones duplicadas.
func (g *GestorStock) CantidadReservada(numeroLote int, pedido string) int {

	pedido = strings.TrimSpace(pedido)

	reservadas := 0

	for _, movimiento := range g.movimientos {

		if movimiento.lote != numeroLote ||
			movimiento.motivo != pedido {

			continue
		}

		switch movimiento.tipo {

		case "Reserva":
			reservadas += movimiento.cantidad

		case "Liberacion", "Entrega":
			reservadas -= movimiento.cantidad
		}
	}

	return reservadas
}

// =====================================================
// 9. LIBERACION DE RESERVAS
// =====================================================

// LiberarReserva devuelve al lote original las plantas
// reservadas que no fueron entregadas al cliente.
//
// Se utiliza cuando un pedido proveniente del stock
// es cancelado total o parcialmente.
func (g *GestorStock) LiberarReserva(
	numeroLote, cantidad int,
	pedido string,
) error {

	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a cero")
	}

	pedido = strings.TrimSpace(pedido)

	if pedido == "" {
		return errors.New("debe indicar el pedido asociado")
	}

	lote, err := g.ConsultarLote(numeroLote)

	if err != nil {
		return err
	}

	reservadas := g.CantidadReservada(numeroLote, pedido)

	if cantidad > reservadas {

		return fmt.Errorf(
			"la cantidad supera la reserva pendiente de %d plantas",
			reservadas,
		)
	}

	// Las plantas no entregadas vuelven a estar
	// disponibles para otros compradores.
	lote.cantidad += cantidad

	g.movimientos = append(g.movimientos, Movimiento{
		lote:     numeroLote,
		tipo:     "Liberacion",
		cantidad: cantidad,
		motivo:   pedido,
		fecha:    time.Now(),
	})

	return nil
}

// =====================================================
// 10. CONFIRMACION DE ENTREGAS
// =====================================================

// ConfirmarEntrega registra la entrega total o parcial
// de plantas previamente reservadas desde el stock.
//
// Las plantas no se descuentan nuevamente porque
// ya fueron descontadas al momento de la reserva.
func (g *GestorStock) ConfirmarEntrega(
	numeroLote, cantidad int,
	pedido string,
) error {

	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a cero")
	}

	pedido = strings.TrimSpace(pedido)

	if pedido == "" {
		return errors.New("debe indicar el pedido asociado")
	}

	if _, err := g.ConsultarLote(numeroLote); err != nil {
		return err
	}

	reservadas := g.CantidadReservada(numeroLote, pedido)

	if cantidad > reservadas {

		return fmt.Errorf(
			"la entrega supera las %d plantas reservadas",
			reservadas,
		)
	}

	g.movimientos = append(g.movimientos, Movimiento{
		lote:     numeroLote,
		tipo:     "Entrega",
		cantidad: cantidad,
		motivo:   pedido,
		fecha:    time.Now(),
	})

	return nil
}

// =====================================================
// 11. VISUALIZACION DEL INVENTARIO
// =====================================================

// MostrarStock presenta todos los lotes registrados,
// incluyendo aquellos que se encuentran en produccion.
func (g *GestorStock) MostrarStock() {

	fmt.Println("\n===== INVENTARIO GENERAL =====")

	lista := g.ListarStock()

	if len(lista) == 0 {
		fmt.Println("No existen lotes registrados.")
		return
	}

	for _, lote := range lista {
		fmt.Println(lote.Resumen())
	}
}

// MostrarDisponibles presenta exclusivamente las
// plantas listas para su comercializacion inmediata.
func (g *GestorStock) MostrarDisponibles() {

	fmt.Println("\n===== STOCK DISPONIBLE =====")

	lista := g.ListarDisponibles()

	if len(lista) == 0 {
		fmt.Println("No existen plantas disponibles.")
		return
	}

	total := 0

	for _, lote := range lista {

		fmt.Println(lote.Resumen())

		total += lote.cantidad
	}

	fmt.Println("-----------------------------------")
	fmt.Println("Total de plantas disponibles:", total)
}

// MostrarPorProducto presenta los lotes disponibles
// correspondientes al codigo solicitado.
func (g *GestorStock) MostrarPorProducto(codigo string) {

	fmt.Println("\n===== DISPONIBILIDAD POR PRODUCTO =====")

	lista := g.ListarPorProducto(codigo)

	if len(lista) == 0 {
		fmt.Println("No existen plantas disponibles de este producto.")
		return
	}

	for _, lote := range lista {
		fmt.Println(lote.Resumen())
	}

	fmt.Println("-----------------------------------")
	fmt.Println("Total disponible:", g.CantidadDisponible(codigo))
}

// =====================================================
// 12. HISTORIAL DE MOVIMIENTOS
// =====================================================

// MostrarMovimientos permite consultar la trazabilidad
// de las operaciones realizadas sobre el inventario.
func (g *GestorStock) MostrarMovimientos() {

	fmt.Println("\n===== HISTORIAL DE STOCK =====")

	if len(g.movimientos) == 0 {
		fmt.Println("No existen movimientos registrados.")
		return
	}

	for _, movimiento := range g.movimientos {

		fmt.Printf(
			"STK-%04d | %s | %d plantas | %s | %s\n",
			movimiento.lote,
			movimiento.tipo,
			movimiento.cantidad,
			movimiento.motivo,
			movimiento.fecha.Format("02-01-2006 15:04"),
		)
	}
}

// =====================================================
// 13. MENU DE GESTION DE STOCK
// =====================================================

// GestionarStock proporciona acceso a las principales
// operaciones del inventario mediante un menu.
//
// Las reservas, ingresos y liberaciones se ejecutaran
// desde los modulos de pedidos, produccion y entregas.
func (g *GestorStock) GestionarStock() {

	for {

		fmt.Println("\n===================================")
		fmt.Println("         GESTION DE STOCK")
		fmt.Println("===================================")
		fmt.Println("1. Listar todos los lotes")
		fmt.Println("2. Consultar plantas disponibles")
		fmt.Println("3. Consultar stock por producto")
		fmt.Println("4. Consultar detalle de un lote")
		fmt.Println("5. Actualizar estado de produccion")
		fmt.Println("6. Confirmar produccion real")
		fmt.Println("7. Consultar historial de movimientos")
		fmt.Println("0. Regresar al menu principal")
		fmt.Println("===================================")
		fmt.Print("Seleccione una opcion: ")

		var opcion int

		if _, err := fmt.Scan(&opcion); err != nil {
			fmt.Println("Opcion no valida.")
			return
		}

		switch opcion {

		case 1:

			g.MostrarStock()

		case 2:

			g.MostrarDisponibles()

		case 3:

			var codigo string

			fmt.Print("Codigo del producto: ")

			if _, err := fmt.Scan(&codigo); err != nil {
				fmt.Println("Codigo no valido.")
				return
			}

			g.MostrarPorProducto(codigo)

		case 4:

			var numero int

			fmt.Print("Numero del lote: ")

			if _, err := fmt.Scan(&numero); err != nil {
				fmt.Println("Numero no valido.")
				return
			}

			lote, err := g.ConsultarLote(numero)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				lote.MostrarDetalle()
			}

		case 5:

			var numero int

			fmt.Print("Numero del lote: ")

			if _, err := fmt.Scan(&numero); err != nil {
				fmt.Println("Numero no valido.")
				return
			}

			lote, err := g.ConsultarLote(numero)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			err = lote.SetEstado("En crecimiento")

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Estado actualizado correctamente.")
			}

		case 6:

			var numero, cantidad int

			fmt.Print("Numero del lote: ")

			if _, err := fmt.Scan(&numero); err != nil {
				fmt.Println("Numero no valido.")
				return
			}

			fmt.Print("Cantidad real de plantas disponibles: ")

			if _, err := fmt.Scan(&cantidad); err != nil {
				fmt.Println("Cantidad no valida.")
				return
			}

			err := g.ConfirmarDisponibilidad(numero, cantidad)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Stock actualizado correctamente.")
			}

		case 7:

			g.MostrarMovimientos()

		case 0:

			return

		default:

			fmt.Println("Opcion no valida.")
		}
	}
}
