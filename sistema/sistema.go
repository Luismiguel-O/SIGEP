package sistema

import (
	"sigep/clientes"
	"sigep/entregas"
	"sigep/pagos"
	"sigep/pedidos"
	"sigep/plantas"
	"sigep/produccion"
	"sigep/stock"
	"sync"
)

// SistemaSIGEP reúne gestores independientes y protege las operaciones compuestas.
type SistemaSIGEP struct {
	Mutex      sync.Mutex
	Clientes   *clientes.GestorClientes
	Plantas    *plantas.GestorPlantas
	Pedidos    *pedidos.GestorPedidos
	Produccion *produccion.GestorProduccion
	Pagos      *pagos.GestorPagos
	Entregas   *entregas.GestorEntregas
	Stock      *stock.GestorStock
}

// New conecta las dependencias sin registros globales.
func New() *SistemaSIGEP {
	s := &SistemaSIGEP{}
	s.Clientes = clientes.NewGestorClientes()
	s.Plantas = plantas.NewGestorPlantas()
	s.Stock = stock.NewGestorStock()
	s.Pedidos = pedidos.NewGestorPedidos(s.Clientes, s.Plantas, s.Stock)
	s.Produccion = produccion.NewGestorProduccion(s.Pedidos, s.Stock)
	s.Pagos = pagos.NewGestorPagos(s.Pedidos)
	s.Entregas = entregas.NewGestorEntregas(s.Pedidos, s.Pagos, s.Produccion, s.Stock)
	s.Clientes.ConfigurarValidadorEliminacion(func(c string) bool { return len(s.Pedidos.ListarPedidosCliente(c)) > 0 })
	s.Pedidos.ConfigurarCancelacion(s.Entregas.CancelarInventario)
	return s
}
