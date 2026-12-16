package portforward

// Generate the controller's ClusterRole into config/rbac.
//go:generate go tool controller-gen webhook rbac:roleName=portfwd paths=./internal/...
