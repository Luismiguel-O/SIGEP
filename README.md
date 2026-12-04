# SIGEP — Sistema de Gestión de Pedidos de Plantas

**Programación Orientada a Objetos · Aprendizaje Autónomo 1 y 2 · Proyecto individual**

## 1. Descripción del proyecto

SIGEP es un prototipo en Go para gestionar los procesos administrativos, comerciales y productivos de una pilonera. La germinación se realiza bajo pedidos confirmados, de acuerdo con la variedad solicitada por cada cliente. El Autónomo 1 estableció la arquitectura mediante paquetes y funciones; el Autónomo 2 incorpora estructuras, constructores, métodos, encapsulamiento, colecciones, errores e interfaces, con registros en memoria y módulos integrados.

## 2. Guía rápida de evaluación para el docente

Cada enlace apunta a la declaración correspondiente en los archivos de la versión final revisada. Los seis criterios valen 2 puntos cada uno.

| Criterio | Evidencia y ubicación exacta |
|---|---|
| 1. Structs, constructores, métodos y colecciones | [Cliente](clientes/clientes.go#L19), [NewCliente](clientes/clientes.go#L50), [Pedido](pedidos/pedidos.go#L26), [NewPedido](pedidos/pedidos.go#L66), [LoteStock](stock/stock.go#L20), [NewLoteStock](stock/stock.go#L62), [registroClientes](clientes/clientes.go#L32), [registroPagos](pagos/pagos.go#L42) |
| 2. Justificación de diseño | [Sección 5](#5-decisiones-de-diseño), [Nombre](clientes/clientes.go#L89), [SetNombre](clientes/clientes.go#L109), [ListarPlantas](plantas/plantas.go#L259) |
| 3. Funcionamiento y demostración | [main](main.go#L259), [GenerarReporteGeneral](main.go#L50), [RegistrarResultado](produccion/produccion.go#L650), [RegistrarEntrega](entregas/entregas.go#L185), [Prueba integrada](#7-ejecución-y-demostración) |
| 4. Encapsulamiento | [Cliente](clientes/clientes.go#L19), [Nombre](clientes/clientes.go#L89), [SetNombre](clientes/clientes.go#L109), [SetTelefono](clientes/clientes.go#L125), [SetEstado](pedidos/pedidos.go#L296), [SetEstado](stock/stock.go#L178) |
| 5. Errores, interfaces y polimorfismo | [NewPago](pagos/pagos.go#L54), [RegistrarAbono](pagos/pagos.go#L385), [Producto](plantas/plantas.go#L19), [ActualizarPrecio](plantas/plantas.go#L277), [Resumible](main.go#L24), [MostrarResumenes](main.go#L32), [GenerarReporteGeneral](main.go#L50) |
| 6. Comentarios y documentación | [NewCliente](clientes/clientes.go#L50), [ActualizarPrecio](plantas/plantas.go#L277), [MostrarResumenes](main.go#L32), [RegistrarResultado](produccion/produccion.go#L650), [NewLoteStock](stock/stock.go#L62) |

### Índice de entidades y constructores

| Entidad | Estructura | Constructor o registro |
|---|---|---|
| Cliente | [Cliente](clientes/clientes.go#L19) | [NewCliente](clientes/clientes.go#L50) |
| PlantaFranca | [PlantaFranca](plantas/plantas.go#L35) | [NewPlantaFranca](plantas/plantas.go#L44) |
| PlantaInjertada | [PlantaInjertada](plantas/plantas.go#L124) | [NewPlantaInjertada](plantas/plantas.go#L133) |
| Pedido | [Pedido](pedidos/pedidos.go#L26) | [NewPedido](pedidos/pedidos.go#L66) |
| LoteSiembra | [LoteSiembra](produccion/produccion.go#L25) | [NewLoteSiembra](produccion/produccion.go#L36) |
| Produccion | [Produccion](produccion/produccion.go#L164) | [NewProduccion](produccion/produccion.go#L279) |
| Pago | [Pago](pagos/pagos.go#L25) | [NewPago](pagos/pagos.go#L54) |
| Entrega | [Entrega](entregas/entregas.go#L20) | [NewEntrega](entregas/entregas.go#L77) |
| LoteStock | [LoteStock](stock/stock.go#L20) | [NewLoteStock](stock/stock.go#L62) |
| Devolución | [Devolucion](pagos/pagos.go#L255) | [RegistrarDevolucion](pagos/pagos.go#L294) (registro directo) |
| Movimiento | [Movimiento](stock/stock.go#L37) | [RegistrarIngreso](stock/stock.go#L271) (registro directo) |

## 3. Objetivo general

Desarrollar un sistema modular en Go que aplique los conceptos de programación orientada a objetos a la gestión comercial y productiva de una pilonera.

## 4. Arquitectura y módulos

```text
SIGEP/
├── main.go
├── go.mod
├── README.md
├── .gitignore
├── clientes/clientes.go
├── plantas/plantas.go
├── pedidos/pedidos.go
├── produccion/produccion.go
├── pagos/pagos.go
├── entregas/entregas.go
└── stock/stock.go
```

| Opción | Responsabilidad | Código |
|---|---|---|
| 1 | Registro, consulta, actualización y eliminación protegida. | [GestionarClientes](clientes/clientes.go#L281) |
| 2 | Catálogo de francas e injertadas, precios y variedades especiales. | [GestionarPlantas](plantas/plantas.go#L521) |
| 3 | Producción bajo pedido o venta desde stock; cancelación total o del saldo. | [GestionarPedidos](pedidos/pedidos.go#L621) |
| 4 | Bandejas, semillas, germinación, injerto y confirmación del resultado real. | [GestionarProduccion](produccion/produccion.go#L723) |
| 5 | Abonos, saldos, devoluciones y comprobantes en consola. | [GestionarPagos](pagos/pagos.go#L573) |
| 6 | Entregas parciales y completas, cortesías y autorización con deuda. | [GestionarEntregas](entregas/entregas.go#L249) |
| 7 | Resumen comercial, financiero e inventario. | [GenerarReporteGeneral](main.go#L50) |
| 8 | Lotes, disponibilidad, reservas, liberaciones y movimientos. | [GestionarStock](stock/stock.go#L741) |

## 5. Decisiones de diseño

### 5.1. Estructuras y constructores

[Cliente](clientes/clientes.go#L19) agrupa atributos de una entidad. [NewCliente](clientes/clientes.go#L50) centraliza las validaciones y devuelve `(*Cliente, error)`. Go utiliza funciones convencionales como constructores. Las estructuras de producción, pagos y stock separan responsabilidades.

```go
type Cliente struct {
    nombre string
    cedula string
    telefono string
}
```

### 5.2. Encapsulamiento y receptores

Los campos con inicial minúscula no se exportan fuera del paquete. [Nombre](clientes/clientes.go#L89) usa receptor por valor para consultar; [SetNombre](clientes/clientes.go#L109) y [SetTelefono](clientes/clientes.go#L125) usan puntero para modificar el objeto original tras validar. La cédula no tiene setter y conserva la clave del map. [ActualizarCliente](clientes/clientes.go#L225) trabaja con una copia antes de confirmar cambios.

```go
func (c Cliente) Nombre() string {
    return c.nombre
}
```

### 5.3. Maps y slices

```go
var registroClientes = make(map[string]*Cliente)
var registroPagos = make(map[int][]*Pago)
var movimientos []Movimiento
```

[registroClientes](clientes/clientes.go#L32) facilita búsqueda por cédula; [registroPagos](pagos/pagos.go#L42) representa una relación de uno a muchos. [RegistrarAbono](pagos/pagos.go#L385) agrega mediante `append` sin fijar capacidad. [registroStock](stock/stock.go#L47) indexa lotes y [movimientos](stock/stock.go#L51) conserva su historial. [ListarPlantas](plantas/plantas.go#L259) genera un slice ordenado para presentación.

### 5.4. Manejo de errores

[NewPago](pagos/pagos.go#L54) valida pedido, monto y forma de pago; [RegistrarAbono](pagos/pagos.go#L385) propaga errores antes de numerar y guardar. [SetEstado](pedidos/pedidos.go#L296) valida transiciones; [EliminarCliente](clientes/clientes.go#L253) impide eliminar clientes asociados. Ejemplo de propagación en RegistrarAbono:

```go
if err != nil {
    return nil, err
}
```

### 5.5. Interfaces y polimorfismo

[Producto](plantas/plantas.go#L19) es implementada por punteros a [PlantaFranca](plantas/plantas.go#L35) y [PlantaInjertada](plantas/plantas.go#L124). [catalogo](plantas/plantas.go#L224) almacena ambos tipos; [ActualizarPrecio](plantas/plantas.go#L277) llama a `producto.SetPrecio(precio)` sin conocer el tipo concreto.

```go
type Resumible interface {
    Resumen() string
}
```

[Resumible](main.go#L24) permite integrar [Resumen](clientes/clientes.go#L153), [Resumen](pedidos/pedidos.go#L337), [Resumen](pagos/pagos.go#L198), [Resumen](stock/stock.go#L218). [GenerarReporteGeneral](main.go#L50) agrega los cuatro tipos a `[]Resumible`; [MostrarResumenes](main.go#L32) invoca el mismo comportamiento:

```go
for _, elemento := range elementos {
    fmt.Println(elemento.Resumen())
}
```

### 5.6. Precisión monetaria

Los importes principales se guardan como `int64` en milésimas de dólar, para representar incluso $0.007 por planta. [CalcularImporte](plantas/plantas.go#L314), [TotalMilesimas](pedidos/pedidos.go#L208), [ImporteExigible](pedidos/pedidos.go#L553), [SaldoPendiente](pagos/pagos.go#L318).

## 6. Integración y reglas del negocio

- **Producción:** [RegistrarResultado](produccion/produccion.go#L650) conserva el estado en producción si faltan plantas; si se alcanza la cantidad requerida, habilita la entrega. Si el pedido se canceló durante la producción, el resultado real se destina al stock.
- **Stock:** [RegistrarPedidoStock](pedidos/pedidos.go#L446) permite vender desde un lote disponible; [ReservarStock](stock/stock.go#L452) descuenta la disponibilidad y [ConfirmarEntrega](stock/stock.go#L595) consume la reserva. [LiberarReserva](stock/stock.go#L540) devuelve las cantidades pendientes al inventario al cancelar.
- **Entregas:** [RegistrarEntrega](entregas/entregas.go#L185) admite entregas parciales, autorización con deuda y excedentes al stock al cerrar producción. Las cortesías de producción se limitan a 50 acumuladas y al excedente real; en modalidad stock no se ofrecen cortesías.
- **Cancelación:** [CancelarPedido](pedidos/pedidos.go#L559) conserva el importe original y cancela únicamente las plantas no entregadas. [cancelarInventario](entregas/entregas.go#L379) coordina la liberación de reservas o el ingreso de plantas sobrantes sin ciclos de importación. El estado interno Cancelado se distingue en pantalla mediante [EstadoVisible](pedidos/pedidos.go#L353).
- **Finanzas:** [TotalNeto](pagos/pagos.go#L274) descuenta devoluciones efectivas de los abonos. [DevolucionPendiente](pagos/pagos.go#L281) calcula el exceso recibido y [RegistrarDevolucion](pagos/pagos.go#L294) valida monto y referencia. No ejecuta transferencias bancarias.
- **Reporte:** [GenerarReporteGeneral](main.go#L50) integra importes originales, cancelados, exigibles, abonos, devoluciones, entregas y stock.

## 7. Ejecución y demostración

Requisito: Go compatible con la versión 1.27 declarada en [go.mod](go.mod).

```bash
go run .
```

El menú contiene las ocho opciones descritas en la sección 4 y la opción 0 para salir.

### Prueba integrada realizada el 4 de diciembre de 2026

| Operación | Resultado observado |
|---|---:|
| Pedido de tomate Miramar franco | 10.000 plantas |
| Precio unitario | $0.130 |
| Pago anticipado | $1.300 |
| Bandejas de 200 cavidades, germinación estimada 95 % | 53 |
| Semillas | 10.600 |
| Producción estimada | 10.070 |
| Producción real confirmada | 10.200 |
| Entrega parcial | 8.000 |
| Cancelación del saldo | 2.000 |
| Stock disponible (canceladas + excedente) | 2.200 |
| Importe cancelado y devuelto | $260 |
| Importe exigible e ingreso neto | $1.040 |
| Saldo por cobrar y devolución pendiente | $0 |

El reporte final confirmó un pedido con saldo cancelado, una entrega, un abono y un lote disponible. Se preservó el historial de devolución con referencia DEV-001.

## 8. Verificación técnica y funcional

```bash
go fmt ./...
go build ./...
go vet ./...
go test ./...
```

En el equipo de desarrollo se ejecutaron estos comandos sin errores visibles y se inició el menú. `go test` indicó `[no test files]`: no existen pruebas automatizadas. Las pruebas manuales incluyeron producción franca e injertada, abonos, sobrepagos, entregas parciales, cortesías, entrega con deuda, ventas desde stock, cancelaciones, devoluciones, protección de clientes asociados y reporte general. La última prueba integrada está documentada en la sección 7. No se afirma cobertura exhaustiva.

## 9. Documentación y limitaciones

Los comentarios explican responsabilidades, validaciones, receptores, colecciones e integración. Los registros permanecen en memoria y se pierden al cerrar el programa. No hay base de datos, autenticación, interfaz gráfica ni comprobantes PDF. Las devoluciones se registran después de efectuarse externamente. Se requiere ampliar las pruebas automatizadas, entradas inválidas y consistencia ante fallos intermedios entre módulos. Las referencias de línea deben actualizarse si cambia el código.

## 10. Proyección futura y conclusión

Se prevé incorporar persistencia, interfaz gráfica, roles, inventario de semillas e insumos, costos, comprobantes y pruebas automatizadas. SIGEP aplica estructuras, métodos, encapsulamiento, interfaces, polimorfismo y colecciones a una necesidad comercial real.

## 11. Contexto académico

Proyecto individual de Programación Orientada a Objetos, desarrollado en Go con Visual Studio Code, Git y GitHub. Aprendizaje Autónomo 1 y 2, 2026.
