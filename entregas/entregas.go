package entregas

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sigep/pagos"
	"sigep/pedidos"
	"sigep/produccion"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Entrega representa un retiro parcial o completo de plantas.
// Los campos privados protegen el historial de entregas.
type Entrega struct {
	numero, numeroPedido, cantidad, cortesia, maxCortesia, pendientes int
	cliente, variedad, receptor, observaciones                        string
	fecha                                                             time.Time
	saldo                                                             int64
}

// Cada pedido puede tener varias entregas, almacenadas en un slice.
var registroEntregas = make(map[int][]*Entrega)
var ultimoNumero int

// TotalesEntregados suma por separado las plantas contratadas y gratuitas.
func TotalesEntregados(numero int) (cantidad, cortesia int) {
	for _, e := range registroEntregas[numero] {
		cantidad += e.cantidad
		cortesia += e.cortesia
	}
	return
}

// disponibilidad recupera el pedido y calcula lo que aun puede entregarse.
func disponibilidad(numero int) (*pedidos.Pedido, int, int, error) {
	p, err := pedidos.ConsultarPedido(numero)
	if err != nil {
		return nil, 0, 0, err
	}
	if p.Estado() != "Listo para entrega" && p.Estado() != "Entregado parcialmente" {
		return nil, 0, 0, errors.New("el pedido no admite nuevas entregas")
	}
	plan, err := produccion.ConsultarProduccion(numero)
	if err != nil {
		return nil, 0, 0, err
	}
	if plan.Estado() != "Finalizada" || plan.PlantasReales() < p.Cantidad() {
		return nil, 0, 0, errors.New("produccion no finalizada o insuficiente")
	}
	entregadas, gratis := TotalesEntregados(numero)
	pendientes := p.Cantidad() - entregadas
	// Reserva todas las plantas contratadas antes de asignar cortesia.
	maximo := min(50-gratis, plan.ExcedenteReal()-gratis)
	if pendientes <= 0 || maximo < 0 {
		return nil, 0, 0, errors.New("no hay plantas pendientes o el registro es inconsistente")
	}
	return p, pendientes, maximo, nil
}

// NewEntrega valida los datos sin modificar el pedido ni consumir un codigo.
func NewEntrega(numero, cantidad, cortesia int, receptor, observaciones string) (*Entrega, error) {
	p, pendientes, maximo, err := disponibilidad(numero)
	if err != nil {
		return nil, err
	}
	if cantidad <= 0 || cantidad > pendientes {
		return nil, errors.New("cantidad fuera del limite pendiente")
	}
	saldo, err := pagos.SaldoPendiente(numero)
	if err != nil {
		return nil, err
	}
	e := &Entrega{numeroPedido: numero, cantidad: cantidad, maxCortesia: maximo, pendientes: pendientes - cantidad, cliente: p.Cliente(), variedad: p.Variedad(), fecha: time.Now(), saldo: saldo, observaciones: strings.TrimSpace(observaciones)}
	if err := e.SetCortesia(cortesia); err != nil {
		return nil, err
	}
	if err := e.SetReceptor(receptor); err != nil {
		return nil, err
	}
	return e, nil
}

// Numero devuelve el identificador de entrega.
func (e Entrega) Numero() int { return e.numero }

// CodigoEntrega devuelve el codigo automatico.
func (e Entrega) CodigoEntrega() string { return fmt.Sprintf("ENT-%04d", e.numero) }

// NumeroPedido devuelve el pedido asociado.
func (e Entrega) NumeroPedido() int { return e.numeroPedido }

// Cantidad devuelve las plantas contratadas retiradas.
func (e Entrega) Cantidad() int { return e.cantidad }

// Cortesia devuelve las plantas gratuitas retiradas.
func (e Entrega) Cortesia() int { return e.cortesia }

// Fecha devuelve la fecha real de entrega.
func (e Entrega) Fecha() string { return e.fecha.Format("02-01-2006") }

// Receptor devuelve el nombre de quien recibe.
func (e Entrega) Receptor() string { return e.receptor }

// Observaciones devuelve las notas registradas.
func (e Entrega) Observaciones() string { return e.observaciones }

// TotalEntregado suma las plantas contratadas y gratuitas.
func (e Entrega) TotalEntregado() int { return e.cantidad + e.cortesia }

// ValidarCortesia conserva la regla comercial de la primera etapa.
func ValidarCortesia(c int) bool { return c >= 0 && c <= 50 }

// CalcularTotalEntregado conserva el calculo original con validacion.
func CalcularTotalEntregado(cantidad, cortesia int) int {
	if cantidad <= 0 || !ValidarCortesia(cortesia) || cantidad > int(^uint(0)>>1)-cortesia {
		return 0
	}
	return cantidad + cortesia
}

// SetCortesia valida el limite acumulado y protege registros confirmados.
func (e *Entrega) SetCortesia(c int) error {
	if e.numero != 0 {
		return errors.New("la entrega ya fue registrada")
	}
	if !ValidarCortesia(c) || c > e.maxCortesia {
		return errors.New("la cortesia supera el limite disponible")
	}
	e.cortesia = c
	return nil
}

// SetReceptor valida el nombre antes de confirmar la entrega.
func (e *Entrega) SetReceptor(r string) error {
	if e.numero != 0 {
		return errors.New("la entrega ya fue registrada")
	}
	r = strings.TrimSpace(r)
	if r == "" {
		return errors.New("el receptor no puede estar vacio")
	}
	e.receptor = r
	return nil
}

// Resumen permite usar la entrega mediante una interfaz comun.
func (e Entrega) Resumen() string {
	return fmt.Sprintf("%s | PED-%04d | %s | %d plantas + %d cortesia | %s", e.CodigoEntrega(), e.numeroPedido, e.cliente, e.cantidad, e.cortesia, e.Fecha())
}

// MostrarDetalle presenta los datos historicos de la entrega.
func (e Entrega) MostrarDetalle() {
	fmt.Println("\n===== COMPROBANTE DE ENTREGA =====")
	if e.numero != 0 {
		fmt.Println("Entrega:", e.CodigoEntrega())
	}
	fmt.Printf("Pedido: PED-%04d\n", e.numeroPedido)
	fmt.Println("Cliente:", e.cliente, "| Variedad:", e.variedad)
	fmt.Println("Plantas contratadas retiradas:", e.cantidad)
	fmt.Println("Cortesia:", e.cortesia)
	fmt.Println("Total fisico entregado:", e.TotalEntregado())
	fmt.Println("Plantas pendientes despues de esta entrega:", e.pendientes)
	fmt.Printf("Saldo financiero al momento de entrega: $%.3f\n", float64(e.saldo)/1000)
	fmt.Println("Fecha:", e.Fecha(), "| Recibido por:", e.receptor)
	fmt.Println("Observaciones:", e.observaciones)
}

// RegistrarEntrega valida nuevamente y exige autorizacion si existe deuda.
func RegistrarEntrega(numero, cantidad, cortesia int, receptor, observaciones string, autorizarDeuda bool) (*Entrega, error) {
	e, err := NewEntrega(numero, cantidad, cortesia, receptor, observaciones)
	if err != nil {
		return nil, err
	}
	if e.saldo > 0 && !autorizarDeuda {
		return nil, errors.New("entrega con deuda no autorizada")
	}
	p, err := pedidos.ConsultarPedido(numero)
	if err != nil {
		return nil, err
	}
	estado := "Entregado parcialmente"
	if e.pendientes == 0 {
		estado = "Entregado"
	}
	// Solo registra la entrega si la transicion del pedido es valida.
	if err := p.SetEstado(estado); err != nil {
		return nil, err
	}
	ultimoNumero++
	e.numero = ultimoNumero
	registroEntregas[numero] = append(registroEntregas[numero], e)
	return e, nil
}

// ConsultarEntrega devuelve una copia del historial de un pedido.
func ConsultarEntrega(numero int) ([]*Entrega, error) {
	if _, err := pedidos.ConsultarPedido(numero); err != nil {
		return nil, err
	}
	return append([]*Entrega(nil), registroEntregas[numero]...), nil
}

// ListarEntregas devuelve todas las entregas ordenadas por codigo.
func ListarEntregas() []*Entrega {
	var lista []*Entrega
	for _, grupo := range registroEntregas {
		lista = append(lista, grupo...)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].numero < lista[j].numero })
	return lista
}

// GestionarEntregas permite registrar retiros y consultar su historial.
func GestionarEntregas() {
	lector := bufio.NewScanner(os.Stdin)
	leer := func(m string) string {
		fmt.Print(m)
		if lector.Scan() {
			return strings.TrimSpace(lector.Text())
		}
		return ""
	}
	for {
		fmt.Println("\n===== GESTION DE ENTREGAS =====\n1. Listar pedidos disponibles para entrega\n2. Registrar entrega\n3. Consultar historial por pedido\n4. Listar todas las entregas\n0. Regresar al menu principal")
		switch leer("Seleccione una opcion: ") {
		case "1":
			encontrados := false
			for _, p := range pedidos.ListarPedidos() {
				if p.Estado() != "Listo para entrega" && p.Estado() != "Entregado parcialmente" {
					continue
				}
				_, pendientes, maximo, err := disponibilidad(p.Numero())
				if err != nil {
					fmt.Println("Error:", err)
					continue
				}
				saldo, err := pagos.SaldoPendiente(p.Numero())
				if err != nil {
					fmt.Println("Error:", err)
					continue
				}
				fmt.Printf("%s | Pendientes: %d | Cortesia disponible: %d | Saldo: $%.3f\n", p.Resumen(), pendientes, maximo, float64(saldo)/1000)
				encontrados = true
			}
			if !encontrados {
				fmt.Println("No existen pedidos disponibles.")
			}
		case "2":
			numero, err := pedidos.ConvertirNumero(leer("Ingrese el numero de pedido: "))
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			p, pendientes, maximo, err := disponibilidad(numero)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			p.MostrarDetalle()
			fmt.Println("Plantas pendientes:", pendientes, "| Cortesia maxima:", maximo)
			cantidad, err := strconv.Atoi(leer("Cantidad de plantas contratadas a retirar: "))
			if err != nil || cantidad <= 0 || cantidad > pendientes {
				fmt.Println("Error: cantidad no valida.")
				continue
			}
			cortesia, err := strconv.Atoi(leer("Plantas de cortesia: "))
			if err != nil || cortesia < 0 || cortesia > maximo {
				fmt.Println("Error: cortesia no valida.")
				continue
			}
			receptor := leer("Recibido por (Enter para usar cliente): ")
			if receptor == "" {
				receptor = p.Cliente()
			}
			obs := leer("Observaciones (opcional): ")
			previa, err := NewEntrega(numero, cantidad, cortesia, receptor, obs)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			previa.MostrarDetalle()
			autorizar := false
			if previa.saldo > 0 {
				fmt.Println("ADVERTENCIA: el pedido mantiene saldo pendiente.")
				autorizar = strings.EqualFold(leer("Autoriza entregar con deuda? (S/N): "), "S")
				if !autorizar {
					fmt.Println("Operacion no realizada.")
					continue
				}
			}
			if !strings.EqualFold(leer("Confirma la entrega? (S/N): "), "S") {
				fmt.Println("Operacion no realizada.")
				continue
			}
			e, err := RegistrarEntrega(numero, cantidad, cortesia, receptor, obs, autorizar)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			e.MostrarDetalle()
			fmt.Println("Entrega registrada. Estado del pedido:", p.Estado())
		case "3":
			numero, err := pedidos.ConvertirNumero(leer("Ingrese el numero de pedido: "))
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			lista, err := ConsultarEntrega(numero)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if len(lista) == 0 {
				fmt.Println("No existen entregas registradas.")
			}
			for _, e := range lista {
				e.MostrarDetalle()
			}
			cantidad, cortesia := TotalesEntregados(numero)
			fmt.Println("Total contratado retirado:", cantidad, "| Cortesia acumulada:", cortesia)
			if err := pagos.MostrarEstadoCuenta(numero); err != nil {
				fmt.Println("Error:", err)
			}
		case "4":
			lista := ListarEntregas()
			if len(lista) == 0 {
				fmt.Println("No existen entregas registradas.")
			}
			for _, e := range lista {
				fmt.Println(e.Resumen())
			}
		case "0", "":
			return
		default:
			fmt.Println("Opcion no valida.")
		}
	}
}
