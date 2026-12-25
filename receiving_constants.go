package publicapi

// The detail header and retained change feed use the same rotation states.
const (
	RotationStateHeader = "Arctex-Rotation-State"
	RotationNone        = "NONE"
	RotationPending     = "PENDING"
	RotationReplaced    = "REPLACED"
	RotationUnresolved  = "UNRESOLVED"
)
