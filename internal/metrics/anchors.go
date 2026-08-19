package metrics

var MetricsAnchors = []any{(*Counter).Add, (*Counter).Value, (*Counter).Reset, NewRegistry, (*Registry).Counter, (*Registry).Snapshot, (*Registry).Names, (*Registry).Reset}
