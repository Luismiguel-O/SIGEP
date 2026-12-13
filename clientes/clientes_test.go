package clientes

import "testing"

// TestSetterNombre comprueba que una modificación inválida no altera el original.
func TestSetterNombre(t *testing.T) {
	c, err := NewCliente("Juan Perez", "0601234567", "0991234567")
	if err != nil {
		t.Fatal(err)
	}
	if c.SetNombre("") == nil || c.Nombre() != "Juan Perez" {
		t.Fatal("Validación incorrecta")
	}
	if err := c.SetNombre("Pedro Perez"); err != nil || c.Nombre() != "Pedro Perez" {
		t.Fatal("Setter incorrecto")
	}
}

// TestGestoresIndependientes comprueba el aislamiento de los registros.
func TestGestoresIndependientes(t *testing.T) {
	a, b := NewGestorClientes(), NewGestorClientes()
	if err := a.RegistrarCliente("Juan Perez", "0601234567", "0991234567"); err != nil {
		t.Fatal(err)
	}
	if a.RegistrarCliente("Juan Perez", "0601234567", "0991234567") == nil {
		t.Fatal("Duplicado aceptado")
	}
	if len(b.ListarClientes()) != 0 {
		t.Fatal("Registro compartido")
	}
}
