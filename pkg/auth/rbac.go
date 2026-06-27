package auth

type Role string

const (
	RoleOwner      Role = "owner"
	RoleAdmin      Role = "admin"
	RoleMember     Role = "member"
	RoleViewer     Role = "viewer"
	RoleSuperAdmin Role = "super_admin"
)

var rolePermissions = map[Role][]string{
	RoleOwner: {
		"stt:transcribe", "stt:stream", "tts:synthesize",
		"transcript:read", "transcript:write", "transcript:delete", "transcript:export",
		"config:read", "config:write",
		"billing:read", "billing:manage",
		"org:manage", "org:invite",
		"api_key:manage", "webhook:manage",
	},
	RoleAdmin: {
		"stt:transcribe", "stt:stream", "tts:synthesize",
		"transcript:read", "transcript:write", "transcript:delete", "transcript:export",
		"config:read", "config:write",
		"billing:read",
		"org:manage", "org:invite",
		"api_key:manage", "webhook:manage",
	},
	RoleMember: {
		"stt:transcribe", "stt:stream", "tts:synthesize",
		"transcript:read", "transcript:write", "transcript:export",
		"config:read",
		"api_key:manage",
	},
	RoleViewer: {
		"transcript:read", "transcript:export",
	},
	RoleSuperAdmin: {
		"admin:*",
	},
}

// PermissionsForRole returns the full permission set for a given role.
func PermissionsForRole(role Role) []string {
	perms, ok := rolePermissions[role]
	if !ok {
		return nil
	}
	result := make([]string, len(perms))
	copy(result, perms)
	return result
}

// PermissionsForRoles returns the deduplicated union of permissions for multiple roles.
func PermissionsForRoles(roles []string) []string {
	seen := make(map[string]struct{})
	var result []string

	for _, r := range roles {
		for _, p := range PermissionsForRole(Role(r)) {
			if _, ok := seen[p]; !ok {
				seen[p] = struct{}{}
				result = append(result, p)
			}
		}
	}
	return result
}
