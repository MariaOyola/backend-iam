// Package security es el kernel compartido de criptografía del servicio:
// hashing de contraseñas (bcrypt, DEC-002) y emisión/verificación de JWT (DEC-001).
// No pertenece a ningún módulo de negocio: todos los módulos lo consumen igual.
package security

import "golang.org/x/crypto/bcrypt"

// PasswordHasher aplica bcrypt con el cost factor definido por configuración.
// DEC-002: cost factor 12 -> ~250-400ms por operación, resistente a fuerza bruta.
type PasswordHasher struct {
	cost int
}

func NewPasswordHasher(cost int) *PasswordHasher {
	if cost < bcrypt.MinCost {
		cost = 12
	}
	return &PasswordHasher{cost: cost}
}

// Hash genera el hash bcrypt de una contraseña en texto plano.
func (h *PasswordHasher) Hash(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), h.cost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Compare valida una contraseña en texto plano contra un hash almacenado.
// Devuelve true si coincide. bcrypt es de tiempo constante por diseño.
func (h *PasswordHasher) Compare(hash, plain string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
	return err == nil
}
