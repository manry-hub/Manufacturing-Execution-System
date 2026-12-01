package model

import "time"

type User struct {
	ID           string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	Username     string    `gorm:"column:username;type:varchar(100);uniqueIndex" json:"username"`
	Name         *string   `gorm:"column:name;type:varchar(100)" json:"name"`
	Email        string    `gorm:"column:email;type:varchar(150);uniqueIndex" json:"email"`
	PasswordHash string    `gorm:"column:password_hash;type:varchar(255)" json:"-"`
	IsActive     bool      `gorm:"column:is_active" json:"isActive"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

func (User) TableName() string { return "users" }

type Role struct {
	ID                  string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	Name                string    `gorm:"column:name;type:varchar(100);uniqueIndex" json:"name"`
	Description         *string   `gorm:"column:description;type:varchar(255)" json:"description"`
	IsBuiltin           bool      `gorm:"column:is_builtin" json:"isBuiltin"`
	ApplicableNodeTypes string    `gorm:"column:applicable_node_types;type:varchar(255)" json:"applicableNodeTypes"`
	CreatedAt           time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt           time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`

	RolePermissions []RolePermission `gorm:"foreignKey:RoleID;references:ID" json:"rolePermissions,omitempty"`
}

func (Role) TableName() string { return "roles" }

type Permission struct {
	ID          string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	Key         string    `gorm:"column:key;type:varchar(100);uniqueIndex" json:"key"`
	Code        string    `gorm:"column:code;type:varchar(100)" json:"code"`
	Module      string    `gorm:"column:module;type:varchar(50)" json:"module"`
	Action      string    `gorm:"column:action;type:varchar(150)" json:"action"`
	Resource    string    `gorm:"column:resource;type:varchar(100)" json:"resource"`
	ValidScope  string    `gorm:"column:valid_scope;type:varchar(50)" json:"validScope"`
	Description *string   `gorm:"column:description;type:varchar(255)" json:"description"`
	Risk        string    `gorm:"column:risk;type:varchar(20)" json:"risk"`
	IsCritical  bool      `gorm:"column:is_critical" json:"isCritical"`
	IsAudited   bool      `gorm:"column:is_audited" json:"isAudited"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (Permission) TableName() string { return "permissions" }

type RolePermission struct {
	ID           string      `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	RoleID       string      `gorm:"column:role_id;type:varchar(36)" json:"roleId"`
	PermissionID string      `gorm:"column:permission_id;type:varchar(36)" json:"permissionId"`
	Permission   *Permission `gorm:"foreignKey:PermissionID;references:ID" json:"permission,omitempty"`
}

func (RolePermission) TableName() string { return "role_permissions" }

type ScopeNode struct {
	ID        string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	ParentID  *string   `gorm:"column:parent_id;type:varchar(36)" json:"parentId"`
	Type      string    `gorm:"column:type;type:varchar(20)" json:"type"`
	Code      string    `gorm:"column:code;type:varchar(50)" json:"code"`
	Name      string    `gorm:"column:name;type:varchar(150)" json:"name"`
	Path      string    `gorm:"column:path;type:varchar(500);uniqueIndex" json:"path"`
	IsActive  bool      `gorm:"column:is_active" json:"isActive"`
	PlantID   *string   `gorm:"column:plant_id;type:varchar(36)" json:"plantId"`
	AreaID    *string   `gorm:"column:area_id;type:varchar(36)" json:"areaId"`
	MachineID *string   `gorm:"column:machine_id;type:varchar(36)" json:"machineId"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

func (ScopeNode) TableName() string { return "scope_nodes" }

type RoleAssignment struct {
	ID          string     `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	UserID      string     `gorm:"column:user_id;type:varchar(36)" json:"userId"`
	RoleID      string     `gorm:"column:role_id;type:varchar(36)" json:"roleId"`
	ScopeNodeID string     `gorm:"column:scope_node_id;type:varchar(36)" json:"scopeNodeId"`
	ValidFrom   time.Time  `gorm:"column:valid_from" json:"validFrom"`
	ValidTo     *time.Time `gorm:"column:valid_to" json:"validTo"`
	GrantedBy   string     `gorm:"column:granted_by;type:varchar(100)" json:"grantedBy"`
	CreatedAt   time.Time  `gorm:"column:created_at" json:"createdAt"`

	User      *User      `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	Role      *Role      `gorm:"foreignKey:RoleID;references:ID" json:"role,omitempty"`
	ScopeNode *ScopeNode `gorm:"foreignKey:ScopeNodeID;references:ID" json:"scopeNode,omitempty"`
}

func (RoleAssignment) TableName() string { return "role_assignments" }

type UserRoleAssignment struct {
	UserID    string    `gorm:"column:user_id;primaryKey;type:varchar(36)" json:"userId"`
	RoleID    string    `gorm:"column:role_id;primaryKey;type:varchar(36)" json:"roleId"`
	ScopeType string    `gorm:"column:scope_type;primaryKey;type:varchar(20)" json:"scopeType"`
	ScopeID   string    `gorm:"column:scope_id;primaryKey;type:varchar(50)" json:"scopeId"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
	Role      *Role     `gorm:"foreignKey:RoleID;references:ID" json:"role,omitempty"`
}

func (UserRoleAssignment) TableName() string { return "user_role_assignments" }

type RefreshToken struct {
	ID         string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	UserID     string    `gorm:"column:user_id;type:varchar(36)" json:"userId"`
	TokenHash  string    `gorm:"column:token_hash;type:varchar(255);uniqueIndex" json:"-"`
	Family     string    `gorm:"column:family;type:varchar(64)" json:"family"`
	IsRevoked  bool      `gorm:"column:is_revoked" json:"isRevoked"`
	ExpiresAt  time.Time `gorm:"column:expires_at" json:"expiresAt"`
	ReplacedBy *string   `gorm:"column:replaced_by;type:varchar(255)" json:"replacedBy"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (RefreshToken) TableName() string { return "refresh_tokens" }

type ServiceAccount struct {
	ID          string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	Name        string    `gorm:"column:name;type:varchar(50);uniqueIndex" json:"name"`
	ClientID    string    `gorm:"column:client_id;type:varchar(50);uniqueIndex" json:"clientId"`
	SecretHash  string    `gorm:"column:secret_hash;type:varchar(255)" json:"-"`
	ScopeType   string    `gorm:"column:scope_type;type:varchar(20)" json:"scopeType"`
	ScopeID     string    `gorm:"column:scope_id;type:varchar(50)" json:"scopeId"`
	Permissions string    `gorm:"column:permissions;type:nvarchar(max)" json:"permissions"`
	IsActive    bool      `gorm:"column:is_active" json:"isActive"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

func (ServiceAccount) TableName() string { return "service_accounts" }

type AuditLog struct {
	ID            int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID        *string   `gorm:"column:user_id;type:varchar(36)" json:"userId"`
	PrincipalType string    `gorm:"column:principal_type;type:varchar(20)" json:"principalType"`
	Actor         string    `gorm:"column:actor;type:varchar(100)" json:"actor"`
	Action        string    `gorm:"column:action;type:varchar(100)" json:"action"`
	EntityType    string    `gorm:"column:entity_type;type:varchar(50)" json:"entityType"`
	EntityID      string    `gorm:"column:entity_id;type:varchar(50)" json:"entityId"`
	Scope         *string   `gorm:"column:scope;type:varchar(50)" json:"scope"`
	Status        string    `gorm:"column:status;type:varchar(20)" json:"status"`
	OldValues     *string   `gorm:"column:old_values;type:nvarchar(max)" json:"oldValues"`
	NewValues     *string   `gorm:"column:new_values;type:nvarchar(max)" json:"newValues"`
	IPAddress     *string   `gorm:"column:ip_address;type:varchar(50)" json:"ipAddress"`
	UserAgent     *string   `gorm:"column:user_agent;type:varchar(255)" json:"userAgent"`
	CreatedAt     time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (AuditLog) TableName() string { return "audit_logs" }

type Plant struct {
	ID        string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	Code      string    `gorm:"column:code;type:varchar(50);uniqueIndex" json:"code"`
	Name      string    `gorm:"column:name;type:varchar(150)" json:"name"`
	Timezone  string    `gorm:"column:timezone;type:varchar(50)" json:"timezone"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

func (Plant) TableName() string { return "plants" }

type Tooling struct {
	ID            string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	Code          string    `gorm:"column:code;type:varchar(50);uniqueIndex" json:"code"`
	Name          string    `gorm:"column:name;type:varchar(150)" json:"name"`
	ToolingType   string    `gorm:"column:tooling_type;type:varchar(50)" json:"toolingType"`
	MaxCycles     *int      `gorm:"column:max_cycles" json:"maxCycles"`
	CurrentCycles int       `gorm:"column:current_cycles" json:"currentCycles"`
	Status        string    `gorm:"column:status;type:varchar(30)" json:"status"`
	CreatedAt     time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (Tooling) TableName() string { return "toolings" }
