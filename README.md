# SIGEP — Sistema de Gestión de Pedidos de Plantas

**Programación Orientada a Objetos (Go) | Evaluación en contacto con el docente**  
**Estudiante:** Luis Miguel Oleas Oleas  
**Fecha:** 13 de diciembre de 2026

## 1. Objetivo y alcance

Transformar el sistema de gestión de una pilonera desarrollado en AA1 y AA2 en una API HTTP/JSON, conservando la lógica de clientes, catálogo, pedidos, producción, pagos, entregas y stock. Se exponen 14 operaciones que permiten reproducir un flujo comercial completo. Se conserva el menú de consola. No se incluye interfaz gráfica, persistencia ni autenticación.

## 2. Ejecución

Requiere Go según `go.mod` (1.27). Desde la raíz:

```bash
go build ./...
go run . -web
```

Servidor local: `http://127.0.0.1:8080`. En otra terminal:

```bash
curl -s http://127.0.0.1:8080/plantas | python3 -m json.tool
```

Para la consola, detener el servidor y ejecutar `go run .`. Cada ejecución crea un sistema independiente en memoria.

## 3. Servicios HTTP

Las solicitudes POST reciben JSON; las GET usan la ruta y devuelven JSON. Los importes son enteros en milésimas de dólar (130 = USD 0,130). Enviar `Content-Type: application/json` en POST. Los errores de validación manejados por el handler retornan 400 con `error`; rutas no registradas usan el comportamiento estándar de ServeMux.

| Método y ruta | Entrada principal | Éxito |
|---|---|---:|
| `POST /clientes` | `{"nombre":"Juan Perez","cedula":"0601234567","telefono":"0991234567"}` | 201 |
| `GET /clientes/{cedula}` | — | 200 |
| `GET /plantas` | — | 200 |
| `POST /pedidos` | `{"cedula":"0601234567","codigo":"P001","cantidad":10000,"fecha_entrega":"20-01-2099"}` | 201 |
| `GET /pedidos/{id}` | — | 200 |
| `POST /produccion/planificar` | `{"pedido":1,"capacidad":200,"germinacion":95}` | 201 |
| `POST /produccion/resultado` | `{"pedido":1,"cantidad":10200}` | 200 |
| `POST /pagos` | `{"pedido":1,"monto_milesimas":1300000,"forma_pago":"Efectivo"}` | 201 |
| `GET /pedidos/{id}/cuenta` | — | 200 |
| `POST /entregas` | `{"pedido":1,"cantidad":8000,"receptor":"Juan Perez"}` | 201 |
| `POST /pedidos/{id}/cancelacion` | `{}` | 200 |
| `POST /devoluciones` | `{"pedido":1,"monto_milesimas":260000,"referencia":"DEV-001"}` | 201 |
| `GET /stock` | — | 200 |
| `GET /reportes/general` | — | 200 |

Los ejemplos forman un escenario secuencial sobre un servidor recién iniciado. Para pedidos de stock se admite `lote`; para injertos se admiten `capacidad_portainjerto`, `germinacion_portainjerto` y `exito_injerto`.

## 4. Diseño y decisiones técnicas

- `SistemaSIGEP` crea los siete gestores e inyecta sus dependencias. Los mapas, slices y contadores pertenecen a instancias, no a registros globales. Los callbacks conectan la validación de eliminación y la cancelación sin ciclos de importación.
- Los campos privados y setters validadores protegen las entidades; los receptores por puntero permiten modificar el objeto original. Los getters permiten construir vistas JSON sin exportar los campos privados.
- `Producto` permite manejar punteros a `PlantaFranca` y `PlantaInjertada` en un catálogo común. `Resumible` permite mostrar entidades heterogéneas en el reporte de consola.
- `net/http` y `encoding/json` evitan dependencias externas. `Entrada` define campos exportados con etiquetas JSON. Las funciones de negocio devuelven errores al handler.
- Un `sync.Mutex` de `SistemaSIGEP` protege cada operación HTTP completa, incluidas lecturas, escrituras y respuesta. Esto evita carreras entre operaciones que afectan varios gestores, a cambio de serializar el acceso al estado. No protege automáticamente llamadas directas fuera del handler.

## 5. Diagramas UML

Vistas complementarias del mismo modelo; se muestran atributos y una selección de métodos (paréntesis abreviados). Las flechas discontinuas hacia gestores indican dependencias; los rombos indican propiedad de registros; las realizaciones de interfaces son implícitas en Go.

![Gestores](docs/uml-gestores.svg)

![Dominio comercial](docs/uml-comercial.svg)

![Dominio operativo](docs/uml-operativo.svg)

## 6. Pruebas y resultados

```bash
go fmt ./...
go build ./...
go vet ./...
go test -v ./...
go test -race ./...
```

Resultados observados en el Mac del estudiante el 13/12/2026: compilación y vet sin errores visibles; `TestSetterNombre`, `TestGestoresIndependientes`, `TestFlujoIntegral` (14 subpruebas), `TestErrores` y `TestConcurrencia` aprobados. El detector de carreras terminó sin reportar carreras en las pruebas ejecutadas.

El escenario de aceptación registra un cliente, consulta el catálogo de 46 productos, solicita 10.000 plantas Miramar por USD 1.300, estima 10.070 plantas, registra 10.200 reales, recibe el pago, entrega 8.000, cancela el saldo y devuelve USD 260. Se comprueba un lote de 2.200 plantas y un ingreso neto de USD 1.040.

La prueba concurrente inicia 40 goroutines, cada una registra y consulta un cliente; el reporte final verifica 40 clientes. Las pruebas de errores verifican JSON mal formado, datos insuficientes y campos desconocidos (HTTP 400). El intento de acceso desde Safari presentó un problema no diagnosticado; `curl` confirmó HTTP 200 y JSON válido en `/plantas` sin cambios de código.

## 7. Limitaciones y mejoras

Datos volátiles, acceso local, sin autenticación, sin interfaz gráfica ni base de datos. El mutex global limita el paralelismo efectivo. Las pruebas directas se concentran en clientes y web; el flujo integrado no cubre todas las ramas (por ejemplo, pedidos de stock e injertos). La ausencia de carreras detectadas no demuestra ausencia universal de errores. Se propone persistencia, control de acceso, pruebas adicionales y una interfaz web en futuras versiones.

## 8. Índice de código

| Tipo | Ubicación |
|---|---|
| `Producto` | [plantas/plantas.go](plantas/plantas.go#L19) |
| `PlantaFranca` | [plantas/plantas.go](plantas/plantas.go#L35) |
| `PlantaInjertada` | [plantas/plantas.go](plantas/plantas.go#L124) |
| `GestorPlantas` | [plantas/plantas.go](plantas/plantas.go#L223) |
| `Entrega` | [entregas/entregas.go](entregas/entregas.go#L20) |
| `GestorEntregas` | [entregas/entregas.go](entregas/entregas.go#L29) |
| `LoteSiembra` | [produccion/produccion.go](produccion/produccion.go#L25) |
| `Produccion` | [produccion/produccion.go](produccion/produccion.go#L164) |
| `GestorProduccion` | [produccion/produccion.go](produccion/produccion.go#L181) |
| `LoteStock` | [stock/stock.go](stock/stock.go#L20) |
| `Movimiento` | [stock/stock.go](stock/stock.go#L37) |
| `GestorStock` | [stock/stock.go](stock/stock.go#L48) |
| `Pago` | [pagos/pagos.go](pagos/pagos.go#L25) |
| `GestorPagos` | [pagos/pagos.go](pagos/pagos.go#L43) |
| `Devolucion` | [pagos/pagos.go](pagos/pagos.go#L266) |
| `SistemaSIGEP` | [sistema/sistema.go](sistema/sistema.go#L15) |
| `Cliente` | [clientes/clientes.go](clientes/clientes.go#L19) |
| `GestorClientes` | [clientes/clientes.go](clientes/clientes.go#L30) |
| `Pedido` | [pedidos/pedidos.go](pedidos/pedidos.go#L26) |
| `GestorPedidos` | [pedidos/pedidos.go](pedidos/pedidos.go#L53) |
| `Resumible` | [main.go](main.go#L19) |

Pruebas: [clientes](clientes/clientes_test.go), [servicios y concurrencia](web/web_test.go). Servidor: [web.go](web/web.go).
