# SIGEP — Sistema de Gestión de Pedidos de Plantas

**Programación Orientada a Objetos · Aprendizaje Autónomo 1 y 2 · Proyecto individual**

## 1. Descripción del proyecto

SIGEP es un prototipo en Go para gestionar los procesos administrativos, comerciales y productivos de una pilonera. La germinación se realiza bajo pedidos confirmados, de acuerdo con la variedad solicitada por cada cliente. El Autónomo 1 estableció la arquitectura mediante paquetes y funciones; el Autónomo 2 incorpora estructuras, constructores, métodos, encapsulamiento, colecciones, errores e interfaces, con registros en memoria y módulos integrados.

## 2. Guía rápida de evaluación para el docente

Los enlaces llevan directamente a las líneas del código fuente en GitHub. Los números corresponden a la versión del Autónomo 2 revisada antes de la entrega.

| Criterio de evaluación | Evidencia y ubicación |
|---|---|
| 1. Structs, constructores, métodos y colecciones (2 puntos) | [Cliente y constructor](clientes/clientes.go#L19-L75), [PlantaFranca](plantas/plantas.go#L35-L68), [PlantaInjertada](plantas/plantas.go#L124-L161), [Pedido](pedidos/pedidos.go#L25-L138), [map de clientes](clientes/clientes.go#L32), [map y slice de pagos](pagos/pagos.go#L42), [append de pagos](pagos/pagos.go#L325-L358). |
| 2. Justificación de decisiones de diseño (2 puntos) | [Sección 5 de este README](#5-decisiones-de-diseño), [receptor por valor](clientes/clientes.go#L79-L91), [receptor por puntero](clientes/clientes.go#L99-L135), [listado mediante slice](plantas/plantas.go#L259-L274). |
| 3. Funcionamiento y demostración (2 puntos) | [Menú principal](main.go#L204), [reporte general](main.go#L56-L199), [planificación](produccion/produccion.go#L278-L417), [registro de entregas](entregas/entregas.go#L174-L198). Véanse las secciones 7 y 8 y el video de entrega. |
| 4. Encapsulamiento (2 puntos) | [Campos no exportados](clientes/clientes.go#L19-L23), [getters](clientes/clientes.go#L79-L91), [setters con validación](clientes/clientes.go#L99-L135), [control de estados](pedidos/pedidos.go#L290-L327). |
| 5. Errores, interfaces y polimorfismo (2 puntos) | [Validación de pagos](pagos/pagos.go#L54-L110), [propagación de errores](pagos/pagos.go#L325-L358), [interfaz Producto](plantas/plantas.go#L19-L30), [catálogo polimórfico](plantas/plantas.go#L223-L305), [interfaz Resumible](main.go#L22-L24), [MostrarResumenes](main.go#L35-L47), [uso en reporte](main.go#L56-L199). |
| 6. Comentarios y documentación (2 puntos) | [Documentación de clientes](clientes/clientes.go#L15-L75), [justificación del catálogo](plantas/plantas.go#L219-L274), [comentarios del polimorfismo](main.go#L17-L47), [registro de pagos](pagos/pagos.go#L325-L358). |

### Índice de entidades y constructores

| Entidad | Estructura | Constructor |
|---|---|---|
| Cliente | [L19](clientes/clientes.go#L19) | [NewCliente, L40](clientes/clientes.go#L40) |
| PlantaFranca | [L35](plantas/plantas.go#L35) | [NewPlantaFranca, L44](plantas/plantas.go#L44) |
| PlantaInjertada | [L124](plantas/plantas.go#L124) | [NewPlantaInjertada, L133](plantas/plantas.go#L133) |
| Pedido | [L25](pedidos/pedidos.go#L25) | [NewPedido, L61](pedidos/pedidos.go#L61) |
| LoteSiembra | [L24](produccion/produccion.go#L24) | [NewLoteSiembra, L35](produccion/produccion.go#L35) |
| Produccion | [L163](produccion/produccion.go#L163) | [NewProduccion, L278](produccion/produccion.go#L278) |
| Pago | [L25](pagos/pagos.go#L25) | [NewPago, L54](pagos/pagos.go#L54) |
| Entrega | [L19](entregas/entregas.go#L19) | [NewEntrega, L66](entregas/entregas.go#L66) |

## 3. Objetivo general

Desarrollar un sistema modular de gestión de pedidos de plantas en Go, aplicando los conceptos de programación orientada a objetos estudiados y representando las reglas comerciales y productivas de la pilonera.

## 4. Arquitectura y módulos

```text
SIGEP/
├── main.go
├── go.mod
├── README.md
├── clientes/clientes.go
├── plantas/plantas.go
├── pedidos/pedidos.go
├── produccion/produccion.go
├── pagos/pagos.go
└── entregas/entregas.go
```

| Módulo | Responsabilidad | Acceso al código |
|---|---|---|
| Clientes | Registro, consulta, listado, actualización y eliminación de clientes. | [GestionarClientes](clientes/clientes.go#L263) |
| Plantas | Catálogo de plantas francas e injertadas, variedades especiales, precios e importes. | [GestionarPlantas](plantas/plantas.go#L521) |
| Pedidos | Registro con código automático, consulta, actualización de fecha y observaciones, cancelación y estados. | [GestionarPedidos](pedidos/pedidos.go#L541) |
| Producción | Cálculo de bandejas, semillas, germinación, éxito de injerto y resultado real. | [GestionarProduccion](produccion/produccion.go#L701) |
| Pagos | Abonos, saldos, historial y estado financiero. | [GestionarPagos](pagos/pagos.go#L507) |
| Entregas | Entregas parciales y completas, cortesías y autorización con deuda. | [GestionarEntregas](entregas/entregas.go#L219) |
| Reporte | Resumen de clientes, pedidos, pagos y valores comerciales. | [GenerarReporteGeneral](main.go#L56) |

## 5. Decisiones de diseño

### 5.1. Estructuras y constructores

Las estructuras representan entidades con atributos y responsabilidades propias. Por ejemplo, [Cliente](clientes/clientes.go#L19-L23):

```go
type Cliente struct {
    nombre   string
    cedula   string
    telefono string
}
```

El constructor [NewCliente](clientes/clientes.go#L40) centraliza la validación y devuelve `(*Cliente, error)`. Go utiliza funciones convencionales como constructores, no constructores especiales del lenguaje. La separación en paquetes facilita mantenimiento y reutilización.

### 5.2. Encapsulamiento y receptores

Los campos con inicial minúscula no se exportan fuera del paquete. Los getters permiten consultar información y los setters validan las modificaciones. La cédula permanece sin setter para conservar la clave del registro.

```go
func (c Cliente) Nombre() string {
    return c.nombre
}
```

[Nombre](clientes/clientes.go#L79-L81) utiliza receptor por valor porque consulta información. [SetNombre](clientes/clientes.go#L99) y [SetTelefono](clientes/clientes.go#L115) utilizan receptores por puntero para modificar el objeto original después de validar los datos. [ActualizarCliente](clientes/clientes.go#L215) utiliza una copia para evitar modificaciones parciales.

### 5.3. Maps y slices

```go
var registroClientes = make(map[string]*Cliente)
var registroPagos = make(map[int][]*Pago)
```

El [map de clientes](clientes/clientes.go#L32) permite buscar por cédula y comprobar duplicados. El [map de pagos](pagos/pagos.go#L42) relaciona cada pedido con un slice dinámico de abonos. [RegistrarAbono](pagos/pagos.go#L325-L358) agrega pagos mediante `append`. La combinación representa una relación de uno a muchos sin fijar anticipadamente el número de registros. [ListarPlantas](plantas/plantas.go#L259-L274) transforma el catálogo en un slice ordenado para su presentación.

### 5.4. Manejo de errores

Las funciones retornan `error` para que el llamador decida cómo actuar. [NewPago](pagos/pagos.go#L54-L110) valida el pedido, monto y forma de pago; [RegistrarAbono](pagos/pagos.go#L325-L358) comprueba el error antes de generar un identificador y almacenar el registro. [SetEstado](pedidos/pedidos.go#L290-L327) rechaza transiciones no permitidas. Esto evita continuar operaciones con datos inválidos.

### 5.5. Interfaces y polimorfismo

**Interfaz Producto.** [Definición](plantas/plantas.go#L19-L30). Las estructuras `PlantaFranca` y `PlantaInjertada` satisfacen la interfaz mediante sus métodos; se almacenan como punteros en el [catálogo](plantas/plantas.go#L223-L242). [ActualizarPrecio](plantas/plantas.go#L277-L287) invoca `producto.SetPrecio(precio)` sin depender del tipo concreto. [MostrarProducto](plantas/plantas.go#L305-L307) invoca `Resumen()` de la implementación correspondiente.

**Interfaz Resumible.** [Definición](main.go#L22-L24):

```go
type Resumible interface {
    Resumen() string
}
```

Implementaciones: [Cliente.Resumen](clientes/clientes.go#L143), [Pedido.Resumen](pedidos/pedidos.go#L330) y [Pago.Resumen](pagos/pagos.go#L201). [GenerarReporteGeneral](main.go#L56-L199) incorpora objetos de los tres tipos en `[]Resumible`. [MostrarResumenes](main.go#L35-L47) recorre la colección e invoca `elemento.Resumen()` para cada objeto. Así se reutiliza una sola función de presentación con diferentes tipos concretos. La opción 7 del menú ejecuta esta aplicación real de polimorfismo.

### 5.6. Precisión monetaria

Los precios e importes se representan internamente mediante enteros en milésimas de dólar, para admitir precios como $0.007 por planta de cebolla. Véanse [CalcularImporte](plantas/plantas.go#L314-L334), [TotalMilesimas](pedidos/pedidos.go#L202) y [SaldoPendiente](pagos/pagos.go#L258). Esta decisión reduce errores de redondeo en los cálculos principales.

## 6. Integración y reglas del negocio

El flujo operativo es cliente → catálogo → pedido → planificación → producción real → entrega. Los abonos se pueden registrar antes, durante o después de la entrega. El estado operativo se distingue del financiero. Los pedidos pueden pasar por Pendiente, En produccion, Listo para entrega, Entregado parcialmente y Entregado; la cancelación se limita al estado Pendiente.

El catálogo incluye variedades de tomate Miramar, Dominique, Tamaris, Syta, Gladiador, Nemoneta, Pietro, Truman y Tiago, cebolla Rojo Sensación y combinaciones injertadas con Monarca, Robusto, Enpower y Briomino. Véase [inicialización del catálogo](plantas/plantas.go#L351-L448).

Las entregas con deuda requieren autorización. Las cortesías no generan cobro, están limitadas a 50 plantas acumuladas por pedido y dependen del excedente real. Véanse [disponibilidad](entregas/entregas.go#L40-L64), [NewEntrega](entregas/entregas.go#L66-L86) y [RegistrarEntrega](entregas/entregas.go#L174-L198).

## 7. Ejecución y demostración

Requisitos: Go compatible con la versión declarada en [go.mod](go.mod), terminal y repositorio local. El sistema utiliza la biblioteca estándar.

```bash
git clone https://github.com/Luismiguel-O/SIGEP.git
cd SIGEP
go run .
```

Menú: 1 Clientes, 2 Plantas, 3 Pedidos, 4 Producción, 5 Pagos, 6 Entregas, 7 Reporte general, 0 Salir.

### Ejemplo integrado para la demostración

| Concepto | Valor |
|---|---:|
| Miramar injertado con Enpower | 7.000 plantas |
| Precio unitario | $0.430 |
| Total | $3.010 |
| Abono inicial | $1.000 |
| Saldo | $2.010 |
| Capacidad de bandeja | 200 |
| Germinación de cada componente | 95% |
| Éxito del injerto | 90% |
| Bandejas por componente | 41 |
| Semillas por componente | 8.200 |
| Producción final estimada | 7.011 |
| Producción real | 7.005 |

Se pueden realizar entregas parciales de 4.000, 2.000 y 1.000 plantas, con 5 plantas de cortesía en la última entrega. El abono final de $2.010 liquida la deuda. El reporte general permite visualizar los registros y saldos resultantes. Este es un escenario reproducible de demostración.

## 8. Verificación técnica y funcional

```bash
go fmt ./...
go build ./...
go vet ./...
go test ./...
```

Durante el desarrollo se comprobó la compilación y el análisis estático en el equipo de desarrollo. El comando `go test` informó que no existen archivos de pruebas automatizadas. Se realizaron pruebas manuales de registro de clientes, rechazo de duplicados, catálogo, pedidos, planificación franca e injertada, producción real, múltiples abonos, rechazo de sobrepagos, entregas parciales con deuda, cortesía, pago posterior a la entrega y reporte general. Estos resultados no equivalen a cobertura automatizada de todos los casos extremos.

## 9. Documentación y limitaciones

Los comentarios del código explican responsabilidades, validaciones, receptores, colecciones e integración. Los registros permanecen en memoria y se pierden al cerrar el programa. No existe todavía base de datos, interfaz gráfica, autenticación ni generación de comprobantes PDF. Se requiere ampliar las pruebas de entradas inválidas y casos extremos. La cancelación de pedidos pendientes con abonos y la eliminación de clientes relacionados con pedidos requieren revisión adicional de integridad. Los números de línea de esta guía deben actualizarse si se modifica el código fuente.

## 10. Proyección futura y conclusión

Se prevé incorporar persistencia, interfaz gráfica, roles, inventario de semillas e insumos, costos, comprobantes, reportes y pruebas automatizadas. SIGEP demuestra la aplicación de los conceptos estudiados a una necesidad real, mediante una arquitectura modular y comportamientos comunes que permiten integrar diferentes entidades.

## 11. Contexto académico

Proyecto individual de Programación Orientada a Objetos, desarrollado en Go con Visual Studio Code, Git y GitHub. Aprendizaje Autónomo 1 y 2, 2026.
