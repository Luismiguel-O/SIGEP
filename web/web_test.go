package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sigep/sistema"
	"strings"
	"sync"
	"testing"
)

// solicitar ejecuta una petición HTTP real contra el handler, sin abrir un puerto.
func solicitar(h http.Handler, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// TestFlujoIntegral comprueba los 14 servicios y la consistencia financiera.
func TestFlujoIntegral(t *testing.T) {
	h := NewHandler(sistema.New())
	pasos := []struct {
		metodo, ruta, cuerpo string
		estado               int
		campo                string
		valor                float64
	}{
		{"POST", "/clientes", `{"nombre":"Juan Perez","cedula":"0601234567","telefono":"0991234567"}`, 201, "", 0},
		{"GET", "/clientes/0601234567", "", 200, "", 0},
		{"GET", "/plantas", "", 200, "", 0},
		{"POST", "/pedidos", `{"cedula":"0601234567","codigo":"P001","cantidad":10000,"fecha_entrega":"20-01-2099"}`, 201, "total_milesimas", 1300000},
		{"GET", "/pedidos/1", "", 200, "numero", 1},
		{"POST", "/produccion/planificar", `{"pedido":1,"capacidad":200,"germinacion":95}`, 201, "estimadas", 10070},
		{"POST", "/produccion/resultado", `{"pedido":1,"cantidad":10200}`, 200, "reales", 10200},
		{"POST", "/pagos", `{"pedido":1,"monto_milesimas":1300000,"forma_pago":"Efectivo"}`, 201, "monto_milesimas", 1300000},
		{"GET", "/pedidos/1/cuenta", "", 200, "saldo_milesimas", 0},
		{"POST", "/entregas", `{"pedido":1,"cantidad":8000,"receptor":"Juan Perez"}`, 201, "cantidad", 8000},
		{"POST", "/pedidos/1/cancelacion", `{}`, 200, "exigible_milesimas", 1040000},
		{"POST", "/devoluciones", `{"pedido":1,"monto_milesimas":260000,"referencia":"DEV-001"}`, 201, "devolucion_pendiente_milesimas", 0},
		{"GET", "/stock", "", 200, "", 0},
		{"GET", "/reportes/general", "", 200, "neto_milesimas", 1040000},
	}
	for _, p := range pasos {
		t.Run(p.metodo+" "+p.ruta, func(t *testing.T) {
			w := solicitar(h, p.metodo, p.ruta, p.cuerpo)
			if w.Code != p.estado {
				t.Fatalf("HTTP %d esperado %d: %s", w.Code, p.estado, w.Body.String())
			}
			if !json.Valid(w.Body.Bytes()) {
				t.Fatal("JSON inválido")
			}
			if p.campo != "" {
				var m map[string]any
				if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
					t.Fatal(err)
				}
				if m[p.campo] != p.valor {
					t.Fatalf("%s: %v esperado %v", p.campo, m[p.campo], p.valor)
				}
			}
			if p.ruta == "/stock" {
				var a []struct {
					Cantidad int `json:"cantidad"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
					t.Fatal(err)
				}
				if len(a) != 1 || a[0].Cantidad != 2200 {
					t.Fatalf("Stock incorrecto: %s", w.Body.String())
				}
			}
			if p.ruta == "/plantas" {
				var a []any
				if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil || len(a) != 46 {
					t.Fatalf("Catálogo incorrecto: %d", len(a))
				}
			}
			t.Logf("HTTP %d: %s", w.Code, p.ruta)
		})
		if t.Failed() {
			return
		}
	}
}

// TestErrores verifica que entradas inválidas no sean aceptadas.
func TestErrores(t *testing.T) {
	h := NewHandler(sistema.New())
	for _, b := range []string{`{`, `{"nombre":""}`, `{"desconocido":1}`} {
		if w := solicitar(h, "POST", "/clientes", b); w.Code != 400 {
			t.Fatalf("Esperado 400: %d", w.Code)
		}
	}
}

// TestConcurrencia lanza 40 escrituras y lecturas simultáneas sobre el mismo sistema.
func TestConcurrencia(t *testing.T) {
	h := NewHandler(sistema.New())
	var wg sync.WaitGroup
	inicio := make(chan struct{})
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-inicio
			ced := fmt.Sprintf("06%08d", i)
			b := fmt.Sprintf(`{"nombre":"Cliente prueba","cedula":"%s","telefono":"0991234567"}`, ced)
			if w := solicitar(h, "POST", "/clientes", b); w.Code != 201 {
				t.Errorf("Registro %d: %s", i, w.Body.String())
			}
			if w := solicitar(h, "GET", "/clientes/"+ced, ""); w.Code != 200 {
				t.Errorf("Consulta %d: %s", i, w.Body.String())
			}
		}(i)
	}
	close(inicio)
	wg.Wait()
	w := solicitar(h, "GET", "/reportes/general", "")
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil || m["clientes"] != float64(40) {
		t.Fatalf("Conteo incorrecto: %s", w.Body.String())
	}
	t.Log("40 registros y 40 consultas concurrentes; 40 clientes conservados")
}
