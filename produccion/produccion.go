package produccion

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

	// Permite recuperar los pedidos registrados.
	"sigep/pedidos"
	"sigep/stock"
)

// ==================================================
// 1. STRUCT LOTE DE SIEMBRA
// ==================================================

// LoteSiembra representa la planificacion de semillas
// y bandejas de una variedad o portainjerto.
type LoteSiembra struct {
	variedad    string
	capacidad   int
	germinacion float64
	bandejas    int
	semillas    int
	estimadas   int
}

// NewLoteSiembra crea un lote y calcula los recursos
// necesarios para obtener la cantidad requerida.
func NewLoteSiembra(
	variedad string,
	cantidad int,
	capacidad int,
	germinacion float64,
) (*LoteSiembra, error) {

	variedad = strings.TrimSpace(variedad)

	if variedad == "" {
		return nil, errors.New("la variedad no puede estar vacia")
	}

	if cantidad <= 0 || capacidad <= 0 {
		return nil, errors.New("cantidad y capacidad deben ser positivas")
	}

	if !ValidarPorcentaje(germinacion) {
		return nil, errors.New("porcentaje de germinacion no valido")
	}

	// Calcula las bandejas considerando las perdidas.
	bandejas := PlanificarSiembra(
		cantidad,
		capacidad,
		germinacion,
	)

	// Comprueba que el calculo sea valido.
	if bandejas <= 0 || bandejas > math.MaxInt/capacidad {
		return nil, errors.New("cantidad de bandejas fuera del rango permitido")
	}

	// Considera la siembra de bandejas completas.
	semillas := bandejas * capacidad

	estimadas := CalcularPlantasGerminadas(
		semillas,
		germinacion,
	)

	// Compensa posibles diferencias de redondeo.
	if estimadas < cantidad {

		if bandejas >= math.MaxInt/capacidad {
			return nil, errors.New("cantidad de semillas fuera del rango permitido")
		}

		bandejas++
		semillas = bandejas * capacidad

		estimadas = CalcularPlantasGerminadas(
			semillas,
			germinacion,
		)
	}

	lote := &LoteSiembra{
		variedad:    variedad,
		capacidad:   capacidad,
		germinacion: germinacion,
		bandejas:    bandejas,
		semillas:    semillas,
		estimadas:   estimadas,
	}

	return lote, nil
}

// Variedad devuelve el nombre de la variedad.
func (l LoteSiembra) Variedad() string {
	return l.variedad
}

// Capacidad devuelve las cavidades por bandeja.
func (l LoteSiembra) Capacidad() int {
	return l.capacidad
}

// Germinacion devuelve el porcentaje esperado.
func (l LoteSiembra) Germinacion() float64 {
	return l.germinacion
}

// Bandejas devuelve las bandejas planificadas.
func (l LoteSiembra) Bandejas() int {
	return l.bandejas
}

// Semillas devuelve las semillas necesarias.
func (l LoteSiembra) Semillas() int {
	return l.semillas
}

// Estimadas devuelve las plantas germinadas estimadas.
func (l LoteSiembra) Estimadas() int {
	return l.estimadas
}

// Resumen devuelve los datos del lote de siembra.
func (l LoteSiembra) Resumen() string {

	return fmt.Sprintf(
		"%s | %d bandejas | %d semillas | %d plantas estimadas",
		l.variedad,
		l.bandejas,
		l.semillas,
		l.estimadas,
	)
}

// MostrarDetalle presenta los recursos del lote.
func (l LoteSiembra) MostrarDetalle() {

	fmt.Println("Variedad:", l.variedad)
	fmt.Println("Cavidades por bandeja:", l.capacidad)
	fmt.Printf("Germinacion estimada: %.2f%%\n", l.germinacion)
	fmt.Println("Bandejas necesarias:", l.bandejas)
	fmt.Println("Semillas necesarias:", l.semillas)
	fmt.Println("Plantas germinadas estimadas:", l.estimadas)
}

// ==================================================
// 2. STRUCT PRODUCCION
// ==================================================

// Produccion representa el proceso productivo
// asociado a un pedido previamente registrado.
type Produccion struct {
	numeroPedido       int
	cantidadSolicitada int
	tipo               string
	loteVariedad       *LoteSiembra
	lotePortainjerto   *LoteSiembra
	exitoInjerto       float64
	plantasEstimadas   int
	plantasReales      int
	fechaInicio        time.Time
	fechaFinalizacion  time.Time
	estado             string
	observaciones      string
}

// El map permite almacenar un plan por cada pedido.
// GestorProduccion encapsula los planes de producción por pedido.
type GestorProduccion struct {
	pedidos *pedidos.GestorPedidos
	stock   *stock.GestorStock

	registroProduccion map[int]*Produccion
}

// NewGestorProduccion inicializa un registro independiente de planes.
func NewGestorProduccion(pedidos *pedidos.GestorPedidos, stock *stock.GestorStock) *GestorProduccion {
	return &GestorProduccion{pedidos: pedidos, stock: stock, registroProduccion: make(map[int]*Produccion)}
}

// ==================================================
// 3. FUNCIONES DE CALCULO
// ==================================================

// ValidarPorcentaje comprueba que el porcentaje
// sea mayor que cero y menor o igual a cien.
func ValidarPorcentaje(porcentaje float64) bool {

	return porcentaje > 0 &&
		porcentaje <= 100 &&
		!math.IsNaN(porcentaje) &&
		!math.IsInf(porcentaje, 0)
}

// CalcularBandejas calcula las bandejas sin perdidas.
func CalcularBandejas(cantidad, capacidad int) int {

	if cantidad <= 0 || capacidad <= 0 {
		return 0
	}

	// Utiliza division entera y considera el residuo.
	bandejas := cantidad / capacidad

	if cantidad%capacidad != 0 {
		bandejas++
	}

	return bandejas
}

// PlanificarSiembra calcula las bandejas considerando
// el porcentaje de germinacion esperado.
func PlanificarSiembra(
	cantidad int,
	capacidad int,
	porcentaje float64,
) int {

	if cantidad <= 0 || capacidad <= 0 {
		return 0
	}

	if !ValidarPorcentaje(porcentaje) {
		return 0
	}

	germinacion := porcentaje / 100

	// Divide la cantidad solicitada por la capacidad
	// efectiva de cada bandeja.
	bandejas := math.Ceil(
		float64(cantidad) /
			(float64(capacidad) * germinacion),
	)

	if math.IsInf(bandejas, 0) ||
		math.IsNaN(bandejas) ||
		bandejas >= float64(math.MaxInt) {
		return 0
	}

	return int(bandejas)
}

// CalcularPlantasGerminadas estima las plantas
// obtenidas a partir de las semillas sembradas.
func CalcularPlantasGerminadas(
	semillas int,
	porcentaje float64,
) int {

	if semillas <= 0 || !ValidarPorcentaje(porcentaje) {
		return 0
	}

	if porcentaje == 100 {
		return semillas
	}

	resultado := math.Floor(
		float64(semillas) * porcentaje / 100,
	)

	if resultado >= float64(math.MaxInt) {
		return 0
	}

	return int(resultado)
}

// ==================================================
// 4. CONSTRUCTOR DE PRODUCCION
// ==================================================

// NewProduccion crea un plan asociado a un pedido.
// Para injertos calcula por separado ambos lotes.
func (g *GestorProduccion) NewProduccion(
	numeroPedido int,
	capacidadVariedad int,
	germinacionVariedad float64,
	capacidadPortainjerto int,
	germinacionPortainjerto float64,
	exitoInjerto float64,
) (*Produccion, error) {

	// Recupera automaticamente los datos del pedido.
	pedido, err := g.pedidos.ConsultarPedido(numeroPedido)

	if err != nil {
		return nil, err
	}

	// Los pedidos desde inventario no requieren una nueva siembra.
	if pedido.Modalidad() == "Stock" {
		return nil, errors.New("el pedido utiliza plantas de stock")
	}

	// Solo permite iniciar pedidos pendientes.
	if pedido.Estado() != "Pendiente" {
		return nil, errors.New("el pedido no se encuentra pendiente")
	}

	cantidad := pedido.Cantidad()

	produccion := &Produccion{
		numeroPedido:       numeroPedido,
		cantidadSolicitada: cantidad,
		tipo:               pedido.Tipo(),
		fechaInicio:        time.Now(),
		estado:             "En produccion",
	}

	// ==============================================
	// PRODUCCION DE PLANTAS FRANCAS
	// ==============================================

	if pedido.Tipo() == "Franca" {

		lote, err := NewLoteSiembra(
			pedido.Variedad(),
			cantidad,
			capacidadVariedad,
			germinacionVariedad,
		)

		if err != nil {
			return nil, err
		}

		produccion.loteVariedad = lote
		produccion.plantasEstimadas = lote.Estimadas()

		return produccion, nil
	}

	// ==============================================
	// PRODUCCION DE PLANTAS INJERTADAS
	// ==============================================

	if pedido.Tipo() != "Injertada" {
		return nil, errors.New("tipo de planta no reconocido")
	}

	if !ValidarPorcentaje(exitoInjerto) {
		return nil, errors.New("porcentaje de exito del injerto no valido")
	}

	// Calcula cuantas parejas de plantas se necesitan
	// considerando las perdidas durante el injerto.
	parejasCalculadas := math.Ceil(
		float64(cantidad) / (exitoInjerto / 100),
	)

	if math.IsInf(parejasCalculadas, 0) ||
		parejasCalculadas >= float64(math.MaxInt) {
		return nil, errors.New("cantidad de injertos fuera del rango permitido")
	}

	parejasNecesarias := int(parejasCalculadas)

	// Compensa posibles diferencias de redondeo.
	if CalcularPlantasGerminadas(
		parejasNecesarias,
		exitoInjerto,
	) < cantidad {
		parejasNecesarias++
	}

	// Calcula las semillas y bandejas de la variedad.
	loteVariedad, err := NewLoteSiembra(
		pedido.Variedad(),
		parejasNecesarias,
		capacidadVariedad,
		germinacionVariedad,
	)

	if err != nil {
		return nil, fmt.Errorf("variedad: %w", err)
	}

	// Calcula las semillas y bandejas del portainjerto.
	lotePortainjerto, err := NewLoteSiembra(
		pedido.Portainjerto(),
		parejasNecesarias,
		capacidadPortainjerto,
		germinacionPortainjerto,
	)

	if err != nil {
		return nil, fmt.Errorf("portainjerto: %w", err)
	}

	// La cantidad de injertos posibles depende
	// del lote con menor cantidad de plantas.
	parejasDisponibles := loteVariedad.Estimadas()

	if lotePortainjerto.Estimadas() < parejasDisponibles {
		parejasDisponibles = lotePortainjerto.Estimadas()
	}

	// Aplica el porcentaje de exito del injerto.
	estimadas := CalcularPlantasGerminadas(
		parejasDisponibles,
		exitoInjerto,
	)

	if estimadas < cantidad {
		return nil, errors.New("la planificacion no cubre el pedido")
	}

	produccion.loteVariedad = loteVariedad
	produccion.lotePortainjerto = lotePortainjerto
	produccion.exitoInjerto = exitoInjerto
	produccion.plantasEstimadas = estimadas

	return produccion, nil
}

// ==================================================
// 5. GETTERS
// ==================================================

// NumeroPedido devuelve el pedido asociado.
func (p Produccion) NumeroPedido() int {
	return p.numeroPedido
}

// CantidadSolicitada devuelve las plantas contratadas.
func (p Produccion) CantidadSolicitada() int {
	return p.cantidadSolicitada
}

// Tipo devuelve el tipo de planta.
func (p Produccion) Tipo() string {
	return p.tipo
}

// PlantasEstimadas devuelve la produccion esperada.
func (p Produccion) PlantasEstimadas() int {
	return p.plantasEstimadas
}

// PlantasReales devuelve la produccion obtenida.
func (p Produccion) PlantasReales() int {
	return p.plantasReales
}

// Estado devuelve el estado de produccion.
func (p Produccion) Estado() string {
	return p.estado
}

// ExcedenteEstimado calcula las plantas adicionales.
func (p Produccion) ExcedenteEstimado() int {

	return p.plantasEstimadas - p.cantidadSolicitada
}

// ExcedenteReal devuelve las plantas adicionales reales.
func (p Produccion) ExcedenteReal() int {

	if p.plantasReales <= p.cantidadSolicitada {
		return 0
	}

	return p.plantasReales - p.cantidadSolicitada
}

// ==================================================
// 6. SETTERS
// ==================================================

// SetObservaciones modifica las notas de produccion.
func (p *Produccion) SetObservaciones(texto string) error {

	if p.estado == "Finalizada" {
		return errors.New("la produccion ya esta finalizada")
	}

	p.observaciones = strings.TrimSpace(texto)

	return nil
}

// SetPlantasReales registra la cantidad obtenida.
func (p *Produccion) SetPlantasReales(cantidad int) error {

	if p.estado == "Finalizada" {
		return errors.New("la produccion ya esta finalizada")
	}

	if cantidad < 0 {
		return errors.New("la cantidad no puede ser negativa")
	}

	p.plantasReales = cantidad

	return nil
}

// ==================================================
// 7. METODOS DE PRODUCCION
// ==================================================

// Resumen devuelve una descripcion breve del proceso.
func (p Produccion) Resumen() string {

	return fmt.Sprintf(
		"PED-%04d | %s | Solicitadas: %d | Estimadas: %d | %s",
		p.numeroPedido,
		p.tipo,
		p.cantidadSolicitada,
		p.plantasEstimadas,
		p.estado,
	)
}

// MostrarDetalle presenta la planificacion completa.
func (p Produccion) MostrarDetalle() {

	fmt.Println("\n===== DETALLE DE PRODUCCION =====")

	fmt.Printf("Pedido: PED-%04d\n", p.numeroPedido)
	fmt.Println("Tipo de planta:", p.tipo)
	fmt.Println("Cantidad solicitada:", p.cantidadSolicitada)
	fmt.Println("Fecha de inicio:", p.fechaInicio.Format("02-01-2006"))
	fmt.Println("Estado:", p.estado)

	fmt.Println("\n--- SIEMBRA DE LA VARIEDAD ---")

	p.loteVariedad.MostrarDetalle()

	// Solo muestra el segundo lote para injertos.
	if p.lotePortainjerto != nil {

		fmt.Println("\n--- SIEMBRA DEL PORTAINJERTO ---")

		p.lotePortainjerto.MostrarDetalle()

		fmt.Printf(
			"Exito estimado del injerto: %.2f%%\n",
			p.exitoInjerto,
		)
	}

	fmt.Println("\n--- RESULTADOS ---")

	fmt.Println("Plantas finales estimadas:", p.plantasEstimadas)
	fmt.Println("Excedente estimado:", p.ExcedenteEstimado())
	fmt.Println("Plantas reales registradas:", p.plantasReales)

	if p.estado == "Finalizada" {

		fmt.Println("Excedente real:", p.ExcedenteReal())

		fmt.Println(
			"Fecha de finalizacion:",
			p.fechaFinalizacion.Format("02-01-2006"),
		)
	}

	if p.observaciones != "" {
		fmt.Println("Observaciones:", p.observaciones)
	}
}

// ==================================================
// 8. OPERACIONES DE GESTION
// ==================================================

// RegistrarProduccion almacena el plan y actualiza
// automaticamente el estado del pedido.
func (g *GestorProduccion) RegistrarProduccion(
	numeroPedido int,
	capacidadVariedad int,
	germinacionVariedad float64,
	capacidadPortainjerto int,
	germinacionPortainjerto float64,
	exitoInjerto float64,
) (*Produccion, error) {

	// Evita duplicar planes para el mismo pedido.
	if _, existe := g.registroProduccion[numeroPedido]; existe {
		return nil, errors.New("el pedido ya tiene un plan de produccion")
	}

	produccion, err := g.NewProduccion(
		numeroPedido,
		capacidadVariedad,
		germinacionVariedad,
		capacidadPortainjerto,
		germinacionPortainjerto,
		exitoInjerto,
	)

	if err != nil {
		return nil, err
	}

	pedido, err := g.pedidos.ConsultarPedido(numeroPedido)

	if err != nil {
		return nil, err
	}

	// Cambia el estado del pedido al iniciar produccion.
	if err := pedido.SetEstado("En produccion"); err != nil {
		return nil, err
	}

	g.registroProduccion[numeroPedido] = produccion

	return produccion, nil
}

// ConsultarProduccion busca el plan de un pedido.
func (g *GestorProduccion) ConsultarProduccion(numeroPedido int) (*Produccion, error) {

	produccion, existe := g.registroProduccion[numeroPedido]

	if !existe {
		return nil, errors.New("produccion no encontrada")
	}

	return produccion, nil
}

// ListarProducciones devuelve un slice ordenado.
func (g *GestorProduccion) ListarProducciones() []*Produccion {

	lista := make([]*Produccion, 0, len(g.registroProduccion))

	for _, produccion := range g.registroProduccion {
		lista = append(lista, produccion)
	}

	sort.Slice(lista, func(i, j int) bool {

		return lista[i].NumeroPedido() <
			lista[j].NumeroPedido()
	})

	return lista
}

// RegistrarResultado registra las plantas obtenidas.
// Si la cantidad es suficiente, finaliza la produccion.
func (g *GestorProduccion) RegistrarResultado(
	numeroPedido int,
	cantidadReal int,
	observaciones string,
) error {

	produccion, err := g.ConsultarProduccion(numeroPedido)

	if err != nil {
		return err
	}

	pedido, err := g.pedidos.ConsultarPedido(numeroPedido)

	if err != nil {
		return err
	}

	// Comprueba que el pedido continue en produccion.
	if pedido.Estado() != "En produccion" && pedido.Estado() != "Cancelado" {
		return errors.New("el pedido no se encuentra en produccion")
	}

	// Trabaja con una copia para evitar cambios parciales.
	copia := *produccion

	if err := copia.SetPlantasReales(cantidadReal); err != nil {
		return err
	}

	if err := copia.SetObservaciones(observaciones); err != nil {
		return err
	}

	// Si el pedido fue cancelado, el resultado real se destina al stock.
	// No se exige alcanzar la cantidad contratada porque ya no existe
	// compromiso de entrega. La finalizacion evita ingresos duplicados.
	if pedido.Estado() == "Cancelado" {
		if cantidadReal > 0 {
			_, err := g.stock.RegistrarIngreso(pedido.CodigoProducto(), pedido.Variedad(), pedido.Tipo(), pedido.Portainjerto(), cantidadReal, "Disponible", pedido.CodigoPedido()+" - Produccion cancelada")
			if err != nil {
				return err
			}
		}
		copia.estado = "Finalizada"
		copia.fechaFinalizacion = time.Now()
		*produccion = copia
		return nil
	}

	// Si la produccion es suficiente, cambia el estado.
	if cantidadReal >= copia.cantidadSolicitada {

		if err := pedido.SetEstado("Listo para entrega"); err != nil {
			return err
		}

		copia.estado = "Finalizada"
		copia.fechaFinalizacion = time.Now()
	}

	// Si faltan plantas, conserva el estado en produccion.
	*produccion = copia

	return nil
}

// ==================================================
// 9. MENU DE PRODUCCION
// ==================================================

// GestionarProduccion permite planificar y registrar
// los resultados productivos de los pedidos.
func (g *GestorProduccion) GestionarProduccion() {

	lector := bufio.NewScanner(os.Stdin)

	leer := func(mensaje string) string {

		fmt.Print(mensaje)

		if lector.Scan() {
			return strings.TrimSpace(lector.Text())
		}

		return ""
	}

	// Lee un numero entero positivo.
	leerEntero := func(mensaje string) (int, error) {

		valor, err := strconv.Atoi(leer(mensaje))

		if err != nil || valor <= 0 {
			return 0, errors.New("ingrese un numero entero positivo")
		}

		return valor, nil
	}

	// Lee un porcentaje y permite punto o coma decimal.
	leerPorcentaje := func(mensaje string) (float64, error) {

		texto := strings.ReplaceAll(leer(mensaje), ",", ".")

		valor, err := strconv.ParseFloat(texto, 64)

		if err != nil || !ValidarPorcentaje(valor) {
			return 0, errors.New("porcentaje no valido")
		}

		return valor, nil
	}

	for {

		fmt.Println("\n===== GESTION DE PRODUCCION =====")
		fmt.Println("1. Listar pedidos pendientes")
		fmt.Println("2. Planificar produccion")
		fmt.Println("3. Consultar produccion")
		fmt.Println("4. Listar producciones")
		fmt.Println("5. Registrar resultado real")
		fmt.Println("0. Regresar al menu principal")

		opcion := leer("Seleccione una opcion: ")

		if opcion == "" {
			return
		}

		switch opcion {

		case "1":

			fmt.Println("\n===== PEDIDOS PENDIENTES =====")

			encontrados := false

			for _, pedido := range g.pedidos.ListarPedidos() {

				if pedido.Estado() == "Pendiente" && pedido.Modalidad() != "Stock" {

					fmt.Println(pedido.Resumen())
					encontrados = true
				}
			}

			if !encontrados {
				fmt.Println("No existen pedidos pendientes.")
			}

		case "2":

			numero, err := pedidos.ConvertirNumero(
				leer("Ingrese el numero de pedido: "),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			pedido, err := g.pedidos.ConsultarPedido(numero)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if pedido.Modalidad() == "Stock" {
				fmt.Println("Error: el pedido utiliza plantas de stock.")
				continue
			}
			if pedido.Estado() != "Pendiente" {
				fmt.Println("Error: el pedido no esta pendiente.")
				continue
			}

			// Muestra los datos recuperados automaticamente.
			pedido.MostrarDetalle()

			fmt.Println("\n===== PLANIFICACION DE SIEMBRA =====")

			fmt.Println("Variedad:", pedido.Variedad())

			capacidadVariedad, err := leerEntero(
				"Cavidades por bandeja de la variedad: ",
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			germinacionVariedad, err := leerPorcentaje(
				"Germinacion estimada de la variedad (%): ",
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			// Estos datos solo se solicitan para injertos.
			var capacidadPortainjerto int
			var germinacionPortainjerto float64
			var exitoInjerto float64

			if pedido.Tipo() == "Injertada" {

				fmt.Println("\nPortainjerto:", pedido.Portainjerto())

				capacidadPortainjerto, err = leerEntero(
					"Cavidades por bandeja del portainjerto: ",
				)

				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				germinacionPortainjerto, err = leerPorcentaje(
					"Germinacion estimada del portainjerto (%): ",
				)

				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				exitoInjerto, err = leerPorcentaje(
					"Porcentaje de exito del injerto: ",
				)

				if err != nil {
					fmt.Println("Error:", err)
					continue
				}
			}

			// Genera una vista previa antes de registrar.
			vistaPrevia, err := g.NewProduccion(
				numero,
				capacidadVariedad,
				germinacionVariedad,
				capacidadPortainjerto,
				germinacionPortainjerto,
				exitoInjerto,
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			vistaPrevia.MostrarDetalle()

			confirmar := strings.ToUpper(
				leer("Confirma el inicio de produccion? (S/N): "),
			)

			if confirmar != "S" {
				fmt.Println("Operacion no realizada.")
				continue
			}

			_, err = g.RegistrarProduccion(
				numero,
				capacidadVariedad,
				germinacionVariedad,
				capacidadPortainjerto,
				germinacionPortainjerto,
				exitoInjerto,
			)

			if err != nil {
				fmt.Println("Error:", err)
			} else {

				fmt.Println("Produccion registrada correctamente.")
				fmt.Println("Estado del pedido: En produccion")
			}

		case "3":

			numero, err := pedidos.ConvertirNumero(
				leer("Ingrese el numero de pedido: "),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			produccion, err := g.ConsultarProduccion(numero)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				produccion.MostrarDetalle()
			}

		case "4":

			lista := g.ListarProducciones()

			if len(lista) == 0 {
				fmt.Println("No existen producciones registradas.")
				continue
			}

			fmt.Println("\n===== LISTADO DE PRODUCCIONES =====")

			for _, produccion := range lista {
				fmt.Println(produccion.Resumen())
			}

		case "5":

			numero, err := pedidos.ConvertirNumero(
				leer("Ingrese el numero de pedido: "),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			produccion, err := g.ConsultarProduccion(numero)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			produccion.MostrarDetalle()

			cantidadReal, err := strconv.Atoi(
				leer("Cantidad total de plantas obtenidas: "),
			)

			if err != nil || cantidadReal < 0 {
				fmt.Println("Error: cantidad no valida.")
				continue
			}

			observaciones := leer(
				"Observaciones de produccion: ",
			)

			// Confirmar antes de modificar la produccion o el inventario.
			fmt.Println("Plantas reales a registrar:", cantidadReal)
			if !strings.EqualFold(leer("Confirma el resultado real? (S/N): "), "S") {
				fmt.Println("Registro de resultado cancelado.")
				continue
			}

			err = g.RegistrarResultado(
				numero,
				cantidadReal,
				observaciones,
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			fmt.Println("Resultado registrado correctamente.")

			if produccion.Estado() == "Finalizada" {

				fmt.Println("Produccion finalizada.")
				pedidoActual, err := g.pedidos.ConsultarPedido(numero)
				if err == nil && pedidoActual.Estado() == "Cancelado" {
					fmt.Println("Produccion destinada al stock comercial.")
				} else {
					fmt.Println("Estado del pedido: Listo para entrega")
				}

				fmt.Println(
					"Excedente real:",
					produccion.ExcedenteReal(),
				)

			} else {

				fmt.Println("Produccion insuficiente.")

				fmt.Println(
					"Plantas faltantes:",
					produccion.CantidadSolicitada()-
						produccion.PlantasReales(),
				)

				fmt.Println("El pedido permanece en produccion.")
			}

		case "0":

			return

		default:

			fmt.Println("Opcion no valida.")
		}
	}
}
