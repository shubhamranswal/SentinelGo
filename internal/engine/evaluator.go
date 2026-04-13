package engine

import "SentinelGo/internal/policy"

type Evaluator struct {
	store *policy.Store
}

func New(store *policy.Store) *Evaluator {
	return &Evaluator{store: store}
}

func (e *Evaluator) Evaluate(role, action string) (bool, string) {
	rolePolicy, ok := e.store.GetRole(role)
	if !ok {
		return false, "unknown role"
	}

	for _, a := range rolePolicy.Actions {
		if a == action {
			return true, ""
		}
	}
	return false, "action not permitted"
}

func (e *Evaluator) HasPermission(role, action string) bool {
	allowed, _ := e.Evaluate(role, action)
	return allowed
}
