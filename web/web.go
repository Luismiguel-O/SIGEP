// Package web expone los gestores mediante HTTP y JSON.
package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sigep/clientes"
	"sigep/pedidos"
	"sigep/plantas"
	"sigep/produccion"
	"sigep/sistema"
	"strconv"
	"time"
)

type datos = map[string]any

// Entrada utiliza campos exportados para decodificar JSON sin exponer los registros privados.
type Entrada struct {
	Nombre                  string  `json:"nombre"`
	Cedula                  string  `json:"cedula"`
	Telefono                string  `json:"telefono"`
	Codigo                  string  `json:"codigo"`
	Cantidad                int     `json:"cantidad"`
	Precio                  int64   `json:"precio_milesimas"`
	Fecha                   string  `json:"fecha_entrega"`
	Observaciones           string  `json:"observaciones"`
	Lote                    int     `json:"lote"`
	Pedido                  int     `json:"pedido"`
	Capacidad               int     `json:"capacidad"`
	Germinacion             float64 `json:"germinacion"`
	CapacidadPortainjerto   int     `json:"capacidad_portainjerto"`
	GerminacionPortainjerto float64 `json:"germinacion_portainjerto"`
	ExitoInjerto            float64 `json:"exito_injerto"`
	Monto                   int64   `json:"monto_milesimas"`
	Forma                   string  `json:"forma_pago"`
	Referencia              string  `json:"referencia"`
	Cortesia                int     `json:"cortesia"`
	Receptor                string  `json:"receptor"`
	AutorizarDeuda          bool    `json:"autorizar_deuda"`
}

// Las vistas JSON usan getters y conservan el encapsulamiento.
func cliente(c *clientes.Cliente) datos {
	return datos{"nombre": c.Nombre(), "cedula": c.Cedula(), "telefono": c.Telefono()}
}
func pedido(p *pedidos.Pedido) datos {
	return datos{"numero": p.Numero(), "codigo": p.CodigoPedido(), "cedula": p.Cedula(), "producto": p.CodigoProducto(), "cantidad": p.Cantidad(), "total_milesimas": p.TotalMilesimas(), "exigible_milesimas": p.ImporteExigible(), "estado": p.EstadoVisible(), "modalidad": p.Modalidad(), "fecha_entrega": p.FechaEntrega()}
}
func plan(p *produccion.Produccion) datos {
	return datos{"pedido": p.NumeroPedido(), "estimadas": p.PlantasEstimadas(), "reales": p.PlantasReales(), "estado": p.Estado(), "resumen": p.Resumen()}
}
func responder(w http.ResponseWriter, estado int, v any) {
	// Establece el formato de respuesta JSON.
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	// Envía el código de estado HTTP.
	w.WriteHeader(estado)

	// Crea el codificador JSON.
	encoder := json.NewEncoder(w)

	// Organiza el JSON con una sangría de cuatro espacios.
	encoder.SetIndent("", "    ")

	// Envía la respuesta JSON organizada.
	_ = encoder.Encode(v)
}

// NewHandler permite usar el mismo servidor en pruebas sin abrir un puerto.
func NewHandler(s *sistema.SistemaSIGEP) http.Handler {
	mux := http.NewServeMux()
	registrar := func(ruta string, estado int, operacion func(*http.Request, Entrada) (any, error)) {
		mux.HandleFunc(ruta, func(w http.ResponseWriter, r *http.Request) {
			var e Entrada
			// Validar el cuerpo antes de bloquear el estado compartido.
			if r.Method == http.MethodPost {
				d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
				d.DisallowUnknownFields()
				if err := d.Decode(&e); err != nil {
					responder(w, 400, datos{"error": err.Error()})
					return
				}
				if d.Decode(new(any)) != io.EOF {
					responder(w, 400, datos{"error": "Se requiere un solo objeto JSON"})
					return
				}
			}
			// Una operación completa puede tocar varios gestores; el mismo mutex protege lecturas y escrituras.
			s.Mutex.Lock()
			defer s.Mutex.Unlock()
			v, err := operacion(r, e)
			if err != nil {
				responder(w, 400, datos{"error": err.Error()})
				return
			}
			responder(w, estado, v)
		})
	}
	id := func(r *http.Request) (int, error) { return strconv.Atoi(r.PathValue("id")) }
	registrar("POST /clientes", 201, func(r *http.Request, e Entrada) (any, error) {
		if err := s.Clientes.RegistrarCliente(e.Nombre, e.Cedula, e.Telefono); err != nil {
			return nil, err
		}
		c, err := s.Clientes.ConsultarCliente(e.Cedula)
		if err != nil {
			return nil, err
		}
		return cliente(c), nil
	})
	registrar("GET /clientes/{cedula}", 200, func(r *http.Request, e Entrada) (any, error) {
		c, err := s.Clientes.ConsultarCliente(r.PathValue("cedula"))
		if err != nil {
			return nil, err
		}
		return cliente(c), nil
	})
	registrar("GET /plantas", 200, func(r *http.Request, e Entrada) (any, error) {
		a := []datos{}
		for _, p := range s.Plantas.ListarPlantas() {
			v := datos{"codigo": p.Codigo(), "nombre": p.Nombre(), "variedad": p.Variedad(), "precio_milesimas": p.PrecioMilesimas()}
			if i, ok := p.(*plantas.PlantaInjertada); ok {
				v["portainjerto"] = i.Portainjerto()
			}
			a = append(a, v)
		}
		return a, nil
	})
	registrar("POST /pedidos", 201, func(r *http.Request, e Entrada) (any, error) {
		precio := e.Precio
		if precio == 0 {
			p, err := s.Plantas.ConsultarPlanta(e.Codigo)
			if err != nil {
				return nil, err
			}
			precio = p.PrecioMilesimas()
		}
		var p *pedidos.Pedido
		var err error
		if e.Lote > 0 {
			p, err = s.Pedidos.RegistrarPedidoStock(e.Cedula, e.Codigo, e.Cantidad, precio, e.Fecha, e.Observaciones, e.Lote)
		} else {
			p, err = s.Pedidos.RegistrarPedido(e.Cedula, e.Codigo, e.Cantidad, precio, e.Fecha, e.Observaciones)
		}
		if err != nil {
			return nil, err
		}
		return pedido(p), nil
	})
	registrar("GET /pedidos/{id}", 200, func(r *http.Request, e Entrada) (any, error) {
		n, err := id(r)
		if err != nil {
			return nil, err
		}
		p, err := s.Pedidos.ConsultarPedido(n)
		if err != nil {
			return nil, err
		}
		return pedido(p), nil
	})
	registrar("POST /produccion/planificar", 201, func(r *http.Request, e Entrada) (any, error) {
		p, err := s.Produccion.RegistrarProduccion(e.Pedido, e.Capacidad, e.Germinacion, e.CapacidadPortainjerto, e.GerminacionPortainjerto, e.ExitoInjerto)
		if err != nil {
			return nil, err
		}
		return plan(p), nil
	})
	registrar("POST /produccion/resultado", 200, func(r *http.Request, e Entrada) (any, error) {
		if err := s.Produccion.RegistrarResultado(e.Pedido, e.Cantidad, e.Observaciones); err != nil {
			return nil, err
		}
		p, err := s.Produccion.ConsultarProduccion(e.Pedido)
		if err != nil {
			return nil, err
		}
		return plan(p), nil
	})
	registrar("POST /pagos", 201, func(r *http.Request, e Entrada) (any, error) {
		p, err := s.Pagos.RegistrarAbono(e.Pedido, e.Monto, e.Forma, e.Referencia, e.Observaciones)
		if err != nil {
			return nil, err
		}
		return datos{"codigo": p.CodigoPago(), "pedido": p.NumeroPedido(), "monto_milesimas": p.MontoMilesimas()}, nil
	})
	cuenta := func(n int) (datos, error) {
		p, err := s.Pedidos.ConsultarPedido(n)
		if err != nil {
			return nil, err
		}
		saldo, err := s.Pagos.SaldoPendiente(n)
		if err != nil {
			return nil, err
		}
		dev, err := s.Pagos.DevolucionPendiente(n)
		if err != nil {
			return nil, err
		}
		estado, err := s.Pagos.EstadoPago(n)
		return datos{"pedido": n, "original_milesimas": p.TotalMilesimas(), "exigible_milesimas": p.ImporteExigible(), "abonado_milesimas": s.Pagos.TotalAbonado(n), "devuelto_milesimas": s.Pagos.TotalDevuelto(n), "saldo_milesimas": saldo, "devolucion_pendiente_milesimas": dev, "estado": estado}, err
	}
	registrar("GET /pedidos/{id}/cuenta", 200, func(r *http.Request, e Entrada) (any, error) {
		n, err := id(r)
		if err != nil {
			return nil, err
		}
		return cuenta(n)
	})
	registrar("POST /entregas", 201, func(r *http.Request, e Entrada) (any, error) {
		v, err := s.Entregas.RegistrarEntrega(e.Pedido, e.Cantidad, e.Cortesia, e.Receptor, e.Observaciones, e.AutorizarDeuda)
		if err != nil {
			return nil, err
		}
		return datos{"codigo": v.CodigoEntrega(), "cantidad": v.Cantidad(), "cortesia": v.Cortesia()}, nil
	})
	registrar("POST /pedidos/{id}/cancelacion", 200, func(r *http.Request, e Entrada) (any, error) {
		n, err := id(r)
		if err != nil {
			return nil, err
		}
		if err = s.Pedidos.CancelarPedido(n); err != nil {
			return nil, err
		}
		p, err := s.Pedidos.ConsultarPedido(n)
		if err != nil {
			return nil, err
		}
		return pedido(p), nil
	})
	registrar("POST /devoluciones", 201, func(r *http.Request, e Entrada) (any, error) {
		if err := s.Pagos.RegistrarDevolucion(e.Pedido, e.Monto, e.Referencia); err != nil {
			return nil, err
		}
		return cuenta(e.Pedido)
	})
	registrar("GET /stock", 200, func(r *http.Request, e Entrada) (any, error) {
		a := []datos{}
		for _, l := range s.Stock.ListarStock() {
			a = append(a, datos{"codigo": l.CodigoLote(), "producto": l.Codigo(), "cantidad": l.Cantidad(), "estado": l.Estado(), "origen": l.Origen()})
		}
		return a, nil
	})
	registrar("GET /reportes/general", 200, func(r *http.Request, e Entrada) (any, error) {
		var neto int64
		for _, p := range s.Pedidos.ListarPedidos() {
			neto += s.Pagos.TotalNeto(p.Numero())
		}
		return datos{"clientes": len(s.Clientes.ListarClientes()), "pedidos": len(s.Pedidos.ListarPedidos()), "entregas": len(s.Entregas.ListarEntregas()), "lotes": len(s.Stock.ListarStock()), "neto_milesimas": neto}, nil
	})
	return mux
}

// Servir limita el acceso a la computadora local durante la evaluación.
func Servir(s *sistema.SistemaSIGEP) error {
	servidor := &http.Server{Addr: "127.0.0.1:8080", Handler: NewHandler(s), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}
	fmt.Println("SIGEP API: http://127.0.0.1:8080")
	return servidor.ListenAndServe()
}
