package logger

// Standardized structured logging fields.
// Use these constants as keys in zap fields to ensure consistency across the application
// and for easy dashboarding/aggregation in tools like Datadog, Kibana or CloudWatch.
const (
	// User & Identity
	FieldUserID    = "user_id"
	FieldSessionID = "session_id"
	FieldUsername  = "username"
	FieldEmail     = "email"
	FieldProvider  = "provider"

	// Request Context
	FieldIP        = "client_ip"
	FieldUserAgent = "user_agent"

	// Event Tracing & Metrics
	FieldEvent   = "event"
	FieldStatus  = "status"     // e.g., "success", "failed"
	FieldLatency = "latency_ms" // in milliseconds
	FieldStage   = "stage"      // e.g., "init", "processing", "complete"

	// Error details
	FieldErrorDesc = "error_desc"
	FieldErrorCode = "error_code"

	// Business Domain specific
	FieldProviderUserID = "provider_user_id"
)
