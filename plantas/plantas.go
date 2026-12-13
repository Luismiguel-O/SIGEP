package plantas

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// ==================================================
// 1. INTERFAZ PRODUCTO
// ==================================================

// Producto define los metodos que deben implementar
// las plantas francas y las plantas injertadas.
type Producto interface {
	Codigo() string
	Nombre() string
	Variedad() string
	PrecioUnitario() float64
	PrecioMilesimas() int64
	SetPrecio(precio int64) error
	Resumen() string
}

// ==================================================
// 2. STRUCT PLANTA FRANCA
// ==================================================

// PlantaFranca representa una planta sin injertar.
// Sus atributos son privados al paquete.
type PlantaFranca struct {
	codigo   string
	nombre   string
	variedad string
	precio   int64
}

// NewPlantaFranca crea y valida una planta franca.
// El precio se recibe en milesimas de dolar.
func NewPlantaFranca(codigo, nombre, variedad string, precio int64) (*PlantaFranca, error) {

	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	nombre = strings.TrimSpace(nombre)
	variedad = strings.TrimSpace(variedad)

	// Valida los campos obligatorios.
	if codigo == "" || nombre == "" || variedad == "" {
		return nil, errors.New("los datos no pueden estar vacios")
	}

	// Crea el objeto.
	planta := &PlantaFranca{
		codigo:   codigo,
		nombre:   nombre,
		variedad: variedad,
	}

	// Valida el precio mediante el setter.
	if err := planta.SetPrecio(precio); err != nil {
		return nil, err
	}

	return planta, nil
}

// Codigo devuelve el identificador de la planta.
func (p PlantaFranca) Codigo() string {
	return p.codigo
}

// Nombre devuelve la especie.
func (p PlantaFranca) Nombre() string {
	return p.nombre
}

// Variedad devuelve la variedad.
func (p PlantaFranca) Variedad() string {
	return p.variedad
}

// PrecioMilesimas devuelve el precio entero.
func (p PlantaFranca) PrecioMilesimas() int64 {
	return p.precio
}

// PrecioUnitario devuelve el precio en dolares.
func (p PlantaFranca) PrecioUnitario() float64 {
	return float64(p.precio) / 1000
}

// SetPrecio modifica el precio mediante un puntero.
func (p *PlantaFranca) SetPrecio(precio int64) error {

	if precio <= 0 {
		return errors.New("el precio debe ser mayor que cero")
	}

	p.precio = precio

	return nil
}

// Resumen devuelve la informacion de la planta franca.
func (p PlantaFranca) Resumen() string {

	return fmt.Sprintf(
		"%s | Franca | %s | %s | $%.3f",
		p.codigo,
		p.nombre,
		p.variedad,
		p.PrecioUnitario(),
	)
}

// ==================================================
// 3. STRUCT PLANTA INJERTADA
// ==================================================

// PlantaInjertada representa una planta con portainjerto.
type PlantaInjertada struct {
	codigo       string
	nombre       string
	variedad     string
	portainjerto string
	precio       int64
}

// NewPlantaInjertada crea y valida un injerto.
func NewPlantaInjertada(codigo, nombre, variedad, portainjerto string, precio int64) (*PlantaInjertada, error) {

	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	nombre = strings.TrimSpace(nombre)
	variedad = strings.TrimSpace(variedad)
	portainjerto = strings.TrimSpace(portainjerto)

	// Valida los atributos obligatorios.
	if codigo == "" || nombre == "" ||
		variedad == "" || portainjerto == "" {

		return nil, errors.New("los datos del injerto no pueden estar vacios")
	}

	// Crea una nueva planta injertada.
	planta := &PlantaInjertada{
		codigo:       codigo,
		nombre:       nombre,
		variedad:     variedad,
		portainjerto: portainjerto,
	}

	// Valida el precio.
	if err := planta.SetPrecio(precio); err != nil {
		return nil, err
	}

	return planta, nil
}

// Codigo devuelve el identificador del injerto.
func (p PlantaInjertada) Codigo() string {
	return p.codigo
}

// Nombre devuelve la especie.
func (p PlantaInjertada) Nombre() string {
	return p.nombre
}

// Variedad devuelve la variedad injertada.
func (p PlantaInjertada) Variedad() string {
	return p.variedad
}

// Portainjerto devuelve el portainjerto utilizado.
func (p PlantaInjertada) Portainjerto() string {
	return p.portainjerto
}

// PrecioMilesimas devuelve el precio entero.
func (p PlantaInjertada) PrecioMilesimas() int64 {
	return p.precio
}

// PrecioUnitario devuelve el precio en dolares.
func (p PlantaInjertada) PrecioUnitario() float64 {
	return float64(p.precio) / 1000
}

// SetPrecio modifica y valida el precio del injerto.
func (p *PlantaInjertada) SetPrecio(precio int64) error {

	if precio <= 0 {
		return errors.New("el precio debe ser mayor que cero")
	}

	p.precio = precio

	return nil
}

// Resumen devuelve la informacion del injerto.
func (p PlantaInjertada) Resumen() string {

	return fmt.Sprintf(
		"%s | Injertada | %s | %s | Portainjerto: %s | $%.3f",
		p.codigo,
		p.nombre,
		p.variedad,
		p.portainjerto,
		p.PrecioUnitario(),
	)
}

// ==================================================
// 4. CATALOGO Y POLIMORFISMO
// ==================================================

// GestorPlantas encapsula un catálogo de plantas francas e injertadas.
type GestorPlantas struct {
	catalogo map[string]Producto
}

// NewGestorPlantas crea un catálogo independiente con los productos iniciales.
func NewGestorPlantas() *GestorPlantas {
	g := &GestorPlantas{catalogo: make(map[string]Producto)}
	g.cargarCatalogoInicial()
	return g
}

// RegistrarProducto almacena una planta franca
// o injertada mediante la misma interfaz.
func (g *GestorPlantas) RegistrarProducto(producto Producto) error {

	if producto == nil {
		return errors.New("producto no valido")
	}

	// Comprueba que el codigo no este registrado.
	if _, existe := g.catalogo[producto.Codigo()]; existe {
		return errors.New("ya existe un producto con ese codigo")
	}

	g.catalogo[producto.Codigo()] = producto

	return nil
}

// ConsultarPlanta busca un producto por su codigo.
func (g *GestorPlantas) ConsultarPlanta(codigo string) (Producto, error) {

	codigo = strings.ToUpper(strings.TrimSpace(codigo))

	producto, existe := g.catalogo[codigo]

	if !existe {
		return nil, errors.New("producto no encontrado")
	}

	return producto, nil
}

// ListarPlantas devuelve un slice de productos.
func (g *GestorPlantas) ListarPlantas() []Producto {

	lista := make([]Producto, 0, len(g.catalogo))

	// Recorre todos los productos del map.
	for _, producto := range g.catalogo {
		lista = append(lista, producto)
	}

	// Ordena los productos por su codigo.
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].Codigo() < lista[j].Codigo()
	})

	return lista
}

// ActualizarPrecio modifica el precio de cualquier producto.
func (g *GestorPlantas) ActualizarPrecio(codigo string, precio int64) error {

	producto, err := g.ConsultarPlanta(codigo)

	if err != nil {
		return err
	}

	// Polimorfismo: funciona con ambos tipos de planta.
	return producto.SetPrecio(precio)
}

// EliminarPlanta elimina un producto del catalogo.
func (g *GestorPlantas) EliminarPlanta(codigo string) error {

	producto, err := g.ConsultarPlanta(codigo)

	if err != nil {
		return err
	}

	delete(g.catalogo, producto.Codigo())

	return nil
}

// MostrarProducto utiliza el metodo Resumen
// sin importar el tipo concreto del producto.
func MostrarProducto(producto Producto) {
	fmt.Println(producto.Resumen())
}

// ==================================================
// 5. CALCULO DE IMPORTES
// ==================================================

// CalcularImporte calcula el valor en milesimas de dolar.
func CalcularImporte(producto Producto, cantidad int) (int64, error) {

	if producto == nil {
		return 0, errors.New("producto no valido")
	}

	if cantidad <= 0 {
		return 0, errors.New("la cantidad debe ser positiva")
	}

	precio := producto.PrecioMilesimas()

	// Evita superar el rango permitido por int64.
	const maximo int64 = 9223372036854775807

	if precio <= 0 || int64(cantidad) > maximo/precio {
		return 0, errors.New("importe fuera del rango permitido")
	}

	return int64(cantidad) * precio, nil
}

// CalcularValor conserva la funcion de la primera etapa.
func CalcularValor(cantidad int, precio float64) float64 {
	return float64(cantidad) * precio
}

// ValidarPrecio comprueba que el precio sea positivo.
func ValidarPrecio(precio float64) bool {
	return precio > 0
}

// ==================================================
// 6. CATALOGO INICIAL DE LA PILONERA
// ==================================================

// cargarCatalogoInicial registra los productos en este gestor.
func (g *GestorPlantas) cargarCatalogoInicial() {

	// Slice con las variedades reales de tomate.
	variedades := []string{
		"Miramar",
		"Dominique",
		"Tamaris",
		"Syta",
		"Gladiador",
		"Nemoneta",
		"Pietro",
		"Truman (3763)",
		"Tiago (3762)",
	}

	// Precios expresados en milesimas de dolar.
	precios := []int64{
		130, 130, 130, 130, 130, 130,
		140, 180, 180,
	}

	// Registra las nueve variedades de tomate franco.
	for i, variedad := range variedades {

		codigo := fmt.Sprintf("P%03d", i+1)

		planta, err := NewPlantaFranca(
			codigo,
			"Tomate",
			variedad,
			precios[i],
		)

		if err == nil {
			g.RegistrarProducto(planta)
		}
	}

	// Registra la cebolla: $7 por cada 1000 plantas.
	cebolla, err := NewPlantaFranca(
		"P010",
		"Cebolla",
		"Rojo Sensacion - Bejo",
		7,
	)

	if err == nil {
		g.RegistrarProducto(cebolla)
	}

	// Portainjertos disponibles en la pilonera.
	portainjertos := []string{
		"Monarca",
		"Robusto",
		"Enpower",
		"Briomino",
	}

	contador := 1

	// Genera las 36 combinaciones de injertos.
	for i, variedad := range variedades {

		// El injerto cuesta $0.30 adicionales.
		precioInjerto := precios[i] + 300

		// Truman y Tiago tienen un precio final de $0.47.
		if precios[i] == 180 {
			precioInjerto = 470
		}

		for _, portainjerto := range portainjertos {

			codigo := fmt.Sprintf("I%03d", contador)

			injerto, err := NewPlantaInjertada(
				codigo,
				"Tomate",
				variedad,
				portainjerto,
				precioInjerto,
			)

			if err == nil {
				g.RegistrarProducto(injerto)
			}

			contador++
		}
	}
}

// ==================================================
// 7. CONVERSION DE PRECIOS
// ==================================================

// ConvertirPrecio transforma dolares escritos como texto
// en milesimas enteras, sin utilizar aritmetica decimal.
func ConvertirPrecio(texto string) (int64, error) {

	texto = strings.TrimSpace(texto)
	texto = strings.ReplaceAll(texto, ",", ".")

	partes := strings.Split(texto, ".")

	if len(partes) > 2 || partes[0] == "" {
		return 0, errors.New("precio no valido")
	}

	// Valida la parte entera.
	for _, caracter := range partes[0] {
		if caracter < '0' || caracter > '9' {
			return 0, errors.New("precio no valido")
		}
	}

	entero, err := strconv.ParseInt(partes[0], 10, 64)

	if err != nil {
		return 0, errors.New("precio no valido")
	}

	decimal := "000"

	// Completa la parte decimal hasta tres digitos.
	if len(partes) == 2 {

		decimal = partes[1]

		if len(decimal) == 0 || len(decimal) > 3 {
			return 0, errors.New("utilice hasta tres decimales")
		}

		for _, caracter := range decimal {
			if caracter < '0' || caracter > '9' {
				return 0, errors.New("precio no valido")
			}
		}

		for len(decimal) < 3 {
			decimal += "0"
		}
	}

	fraccion, err := strconv.ParseInt(decimal, 10, 64)

	if err != nil {
		return 0, errors.New("precio no valido")
	}

	const maximo int64 = 9223372036854775807

	if entero > (maximo-fraccion)/1000 {
		return 0, errors.New("precio fuera del rango permitido")
	}

	precio := entero*1000 + fraccion

	if precio <= 0 {
		return 0, errors.New("el precio debe ser positivo")
	}

	return precio, nil
}

// ==================================================
// 8. MENU DE GESTION DE PLANTAS
// ==================================================

// GestionarPlantas presenta el menu del catalogo.
func (g *GestorPlantas) GestionarPlantas() {

	lector := bufio.NewScanner(os.Stdin)

	// Funcion auxiliar para leer datos.
	leer := func(mensaje string) string {

		fmt.Print(mensaje)

		if lector.Scan() {
			return strings.TrimSpace(lector.Text())
		}

		return ""
	}

	for {

		fmt.Println("\n===== GESTION DE PLANTAS =====")
		fmt.Println("1. Listar plantas francas")
		fmt.Println("2. Listar plantas injertadas")
		fmt.Println("3. Consultar producto")
		fmt.Println("4. Registrar variedad especial")
		fmt.Println("5. Actualizar precio")
		fmt.Println("6. Eliminar producto")
		fmt.Println("7. Calcular importe")
		fmt.Println("0. Regresar al menu principal")

		opcion := leer("Seleccione una opcion: ")

		if opcion == "" {
			return
		}

		switch opcion {

		case "1":

			fmt.Println("\n===== PLANTAS FRANCAS =====")

			for _, producto := range g.ListarPlantas() {

				// Comprueba el tipo concreto del producto.
				if _, ok := producto.(*PlantaFranca); ok {
					MostrarProducto(producto)
				}
			}

		case "2":

			fmt.Println("\n===== PLANTAS INJERTADAS =====")

			for _, producto := range g.ListarPlantas() {

				if _, ok := producto.(*PlantaInjertada); ok {
					MostrarProducto(producto)
				}
			}

		case "3":

			codigo := leer("Ingrese el codigo: ")

			producto, err := g.ConsultarPlanta(codigo)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				MostrarProducto(producto)
			}

		case "4":

			fmt.Println("1. Planta franca")
			fmt.Println("2. Planta injertada")

			tipo := leer("Seleccione el tipo: ")

			if tipo != "1" && tipo != "2" {
				fmt.Println("Error: tipo no valido.")
				continue
			}

			codigo := leer("Ingrese el codigo: ")
			nombre := leer("Ingrese la especie: ")
			variedad := leer("Ingrese la variedad: ")

			precio, err := ConvertirPrecio(
				leer("Ingrese el precio acordado: "),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			// Variable de tipo interfaz.
			var producto Producto

			if tipo == "1" {

				producto, err = NewPlantaFranca(
					codigo, nombre, variedad, precio,
				)

			} else {

				portainjerto := leer("Ingrese el portainjerto: ")

				producto, err = NewPlantaInjertada(
					codigo, nombre, variedad,
					portainjerto, precio,
				)
			}

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			err = g.RegistrarProducto(producto)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Producto registrado correctamente.")
			}

		case "5":

			codigo := leer("Ingrese el codigo: ")

			precio, err := ConvertirPrecio(
				leer("Ingrese el nuevo precio: "),
			)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			err = g.ActualizarPrecio(codigo, precio)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Precio actualizado correctamente.")
			}

		case "6":

			codigo := leer("Ingrese el codigo: ")

			err := g.EliminarPlanta(codigo)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Producto eliminado correctamente.")
			}

		case "7":

			codigo := leer("Ingrese el codigo: ")

			producto, err := g.ConsultarPlanta(codigo)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			cantidad, err := strconv.Atoi(
				leer("Ingrese la cantidad de plantas: "),
			)

			if err != nil {
				fmt.Println("Error: cantidad no valida.")
				continue
			}

			total, err := CalcularImporte(producto, cantidad)

			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			fmt.Println("\n===== RESUMEN DEL IMPORTE =====")

			MostrarProducto(producto)

			fmt.Println("Cantidad:", cantidad)

			fmt.Printf(
				"Valor total: $%.3f\n",
				float64(total)/1000,
			)

		case "0":

			return

		default:

			fmt.Println("Opcion no valida.")
		}
	}
}
