package domain

// RoleAssignment es un rol vigente de un usuario, con su centro (si aplica).
type RoleAssignment struct {
	RoleName         string
	TrainingCenterID *string
}

// FeatureGrant es un feature efectivo del usuario ya resuelto:
// rol -> feature -> scope, con overrides de user_scope_override aplicados
// (aditivos u restrictivos), tal como lo describe rbac-design.md.
type FeatureGrant struct {
	FeatureCode string
	ScopeType   string
}

// Code devuelve el formato "FEATURE_CODE:SCOPE_TYPE" que viaja en el JWT.
func (f FeatureGrant) Code() string {
	return f.FeatureCode + ":" + f.ScopeType
}

// AccessProfile es el resultado de calcular el RBAC completo de un usuario:
// exactamente lo que rbac-design.md describe que debe pre-calcularse en el JWT.
type AccessProfile struct {
	Roles            []RoleAssignment
	Features         []FeatureGrant
	Modules          []string // módulos donde el usuario tiene >=1 feature activo
	TrainingCenterID *string  // primer centro no nulo entre sus roles (si existe)
}

// RoleNames devuelve solo los nombres de rol, para el payload del JWT/login.
func (p AccessProfile) RoleNames() []string {
	names := make([]string, 0, len(p.Roles))
	for _, r := range p.Roles {
		names = append(names, r.RoleName)
	}
	return names
}

// FeatureCodes devuelve los features en formato "CODE:SCOPE" para el JWT.
func (p AccessProfile) FeatureCodes() []string {
	codes := make([]string, 0, len(p.Features))
	for _, f := range p.Features {
		codes = append(codes, f.Code())
	}
	return codes
}
