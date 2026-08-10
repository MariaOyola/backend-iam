package postgres

import (
	"context"
	"database/sql"

	"iam-api/internal/modules/auth/domain"
)

type AccessRepository struct {
	db *sql.DB
}

func NewAccessRepository(db *sql.DB) *AccessRepository {
	return &AccessRepository{db: db}
}

// GetAccessProfile calcula el RBAC efectivo del usuario siguiendo
// rbac-design.md: role -> feature -> scope, con overrides individuales
// (rbac.user_scope_override) aplicados encima (aditivos o restrictivos).
func (r *AccessRepository) GetAccessProfile(ctx context.Context, userID string) (*domain.AccessProfile, error) {
	roles, trainingCenterID, err := r.loadRoles(ctx, userID)
	if err != nil {
		return nil, err
	}

	// feature_code -> {scope_type, module_code}
	type grant struct{ scope, module string }
	effective := make(map[string]grant)

	baseRows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT f.code, rf.scope_type, m.code
		FROM rbac.user_role ur
		JOIN rbac.role_feature rf ON rf.role_id = ur.role_id
		JOIN rbac_catalog.feature f ON f.id = rf.feature_id
		JOIN rbac_catalog.module m ON m.id = f.module_id
		WHERE ur.user_id = $1
		  AND f.is_active = true
		  AND (ur.expires_at IS NULL OR ur.expires_at > now())
	`, userID)
	if err != nil {
		return nil, err
	}
	defer baseRows.Close()

	for baseRows.Next() {
		var code, scope, moduleCode string
		if err := baseRows.Scan(&code, &scope, &moduleCode); err != nil {
			return nil, err
		}
		effective[code] = grant{scope: scope, module: moduleCode}
	}
	if err := baseRows.Err(); err != nil {
		return nil, err
	}

	// Overrides individuales: is_allowed=true agrega/reemplaza, false elimina.
	overrideRows, err := r.db.QueryContext(ctx, `
		SELECT f.code, uso.scope_type, uso.is_allowed, m.code
		FROM rbac.user_scope_override uso
		JOIN rbac_catalog.feature f ON f.id = uso.feature_id
		JOIN rbac_catalog.module m ON m.id = f.module_id
		WHERE uso.user_id = $1
		  AND (uso.expires_at IS NULL OR uso.expires_at > now())
	`, userID)
	if err != nil {
		return nil, err
	}
	defer overrideRows.Close()

	for overrideRows.Next() {
		var code, scope, moduleCode string
		var isAllowed bool
		if err := overrideRows.Scan(&code, &scope, &isAllowed, &moduleCode); err != nil {
			return nil, err
		}
		if isAllowed {
			effective[code] = grant{scope: scope, module: moduleCode}
		} else {
			delete(effective, code)
		}
	}
	if err := overrideRows.Err(); err != nil {
		return nil, err
	}

	features := make([]domain.FeatureGrant, 0, len(effective))
	moduleSet := map[string]struct{}{}
	for code, g := range effective {
		features = append(features, domain.FeatureGrant{FeatureCode: code, ScopeType: g.scope})
		moduleSet[g.module] = struct{}{}
	}
	modules := make([]string, 0, len(moduleSet))
	for m := range moduleSet {
		modules = append(modules, m)
	}

	return &domain.AccessProfile{
		Roles:            roles,
		Features:         features,
		Modules:          modules,
		TrainingCenterID: trainingCenterID,
	}, nil
}

func (r *AccessRepository) loadRoles(ctx context.Context, userID string) ([]domain.RoleAssignment, *string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT ro.name, ur.training_center_id
		FROM rbac.user_role ur
		JOIN rbac.role ro ON ro.id = ur.role_id
		WHERE ur.user_id = $1
		  AND (ur.expires_at IS NULL OR ur.expires_at > now())
	`, userID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var roles []domain.RoleAssignment
	var trainingCenterID *string
	for rows.Next() {
		var name string
		var center *string
		if err := rows.Scan(&name, &center); err != nil {
			return nil, nil, err
		}
		roles = append(roles, domain.RoleAssignment{RoleName: name, TrainingCenterID: center})
		if trainingCenterID == nil && center != nil {
			trainingCenterID = center
		}
	}
	return roles, trainingCenterID, rows.Err()
}
