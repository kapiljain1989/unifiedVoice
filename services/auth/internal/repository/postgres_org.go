package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/auth/internal/domain"

	apperrors "github.com/unifiedvoice/pkg/errors"
)

type postgresOrgRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresOrgRepo(pool *pgxpool.Pool) OrganizationRepository {
	return &postgresOrgRepo{pool: pool}
}

func (r *postgresOrgRepo) Create(ctx context.Context, org *domain.Organization) error {
	query := `
		INSERT INTO organizations (org_id, tenant_id, name, plan)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at`

	return r.pool.QueryRow(ctx, query,
		org.OrgID, org.TenantID, org.Name, org.Plan,
	).Scan(&org.CreatedAt, &org.UpdatedAt)
}

func (r *postgresOrgRepo) GetByID(ctx context.Context, orgID string) (*domain.Organization, error) {
	query := `
		SELECT org_id, tenant_id, name, plan, created_at, updated_at
		FROM organizations WHERE org_id = $1`

	org := &domain.Organization{}
	err := r.pool.QueryRow(ctx, query, orgID).Scan(
		&org.OrgID, &org.TenantID, &org.Name, &org.Plan, &org.CreatedAt, &org.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("organization", orgID)
		}
		return nil, err
	}
	return org, nil
}

func (r *postgresOrgRepo) ListAllWithMemberCounts(ctx context.Context) ([]TenantInfo, error) {
	query := `
		SELECT o.tenant_id, o.name, o.plan, COUNT(om.user_id) as member_count
		FROM organizations o
		LEFT JOIN org_members om ON o.org_id = om.org_id
		GROUP BY o.tenant_id, o.name, o.plan
		ORDER BY o.name`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tenants []TenantInfo
	for rows.Next() {
		var t TenantInfo
		if err := rows.Scan(&t.TenantID, &t.OrgName, &t.Plan, &t.MemberCount); err != nil {
			return nil, err
		}
		tenants = append(tenants, t)
	}
	return tenants, rows.Err()
}

type postgresOrgMemberRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresOrgMemberRepo(pool *pgxpool.Pool) OrgMemberRepository {
	return &postgresOrgMemberRepo{pool: pool}
}

func (r *postgresOrgMemberRepo) Add(ctx context.Context, member *domain.OrgMember) error {
	query := `
		INSERT INTO org_members (user_id, org_id, role)
		VALUES ($1, $2, $3)
		RETURNING joined_at`

	return r.pool.QueryRow(ctx, query,
		member.UserID, member.OrgID, member.Role,
	).Scan(&member.JoinedAt)
}

func (r *postgresOrgMemberRepo) GetByUserAndOrg(ctx context.Context, userID, orgID string) (*domain.OrgMember, error) {
	query := `
		SELECT user_id, org_id, role, joined_at
		FROM org_members WHERE user_id = $1 AND org_id = $2`

	member := &domain.OrgMember{}
	err := r.pool.QueryRow(ctx, query, userID, orgID).Scan(
		&member.UserID, &member.OrgID, &member.Role, &member.JoinedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("org_member", userID)
		}
		return nil, err
	}
	return member, nil
}

func (r *postgresOrgMemberRepo) ListByOrg(ctx context.Context, orgID string) ([]domain.OrgMember, error) {
	query := `
		SELECT user_id, org_id, role, joined_at
		FROM org_members WHERE org_id = $1 ORDER BY joined_at`

	rows, err := r.pool.Query(ctx, query, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []domain.OrgMember
	for rows.Next() {
		var m domain.OrgMember
		if err := rows.Scan(&m.UserID, &m.OrgID, &m.Role, &m.JoinedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *postgresOrgMemberRepo) UpdateRole(ctx context.Context, userID, orgID, role string) error {
	query := `UPDATE org_members SET role = $3 WHERE user_id = $1 AND org_id = $2`
	tag, err := r.pool.Exec(ctx, query, userID, orgID, role)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("org_member", userID)
	}
	return nil
}

func (r *postgresOrgMemberRepo) Remove(ctx context.Context, userID, orgID string) error {
	query := `DELETE FROM org_members WHERE user_id = $1 AND org_id = $2`
	tag, err := r.pool.Exec(ctx, query, userID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("org_member", userID)
	}
	return nil
}

func (r *postgresOrgMemberRepo) CountByOrgAndRole(ctx context.Context, orgID, role string) (int, error) {
	query := `SELECT COUNT(*) FROM org_members WHERE org_id = $1 AND role = $2`
	var count int
	err := r.pool.QueryRow(ctx, query, orgID, role).Scan(&count)
	return count, err
}

func (r *postgresOrgMemberRepo) ListByUser(ctx context.Context, userID string) ([]domain.OrgMember, error) {
	query := `
		SELECT user_id, org_id, role, joined_at
		FROM org_members WHERE user_id = $1 ORDER BY joined_at`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []domain.OrgMember
	for rows.Next() {
		var m domain.OrgMember
		if err := rows.Scan(&m.UserID, &m.OrgID, &m.Role, &m.JoinedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}
