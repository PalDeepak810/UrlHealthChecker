package model

import "time"


// tenant represents an organization or workspace (used to isolate data)
type Tenant struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}


// user represents an authenticated account belonging to a single Tenant.
type User struct{
	ID string `json:"id"`
	TenantID string `json:"tenant_id"`
	Email string `json:"email"`
	PasswordHash string `json:"-"` // No serialization
	Role string `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}


// Monitor represents a URL that a tenant wants checked on a schedule.
type Monitor struct{
	ID string `json:"id"`
	TenantID string `json:"tenant_id"`
	URL string `json:"url"`
	IntervalSeconds int `json:"interval_seconds"`
	Active bool `json:"active"`
	NextCheckAt time.Time `json:"next_check_at"`
	LastStatus string `json:"last_status"`
	CreatedAt time.Time `json:"created_at"`
}


//CheckResult stores the outcome of a single HTTP health check for a Monitor
type CheckResult struct{
	ID         string    `json:"id"`
	MonitorID  string    `json:"monitor_id"`
	TenantID   string    `json:"tenant_id"`
	StatusCode int       `json:"status_code"`
	DurationMs int64     `json:"duration_ms"`
	Error      string    `json:"error,omitempty"`
	CheckedAt  time.Time `json:"checked_at"`
}