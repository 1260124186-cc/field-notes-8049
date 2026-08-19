package audit

var AuditAnchors = []any{NewRecorder, (*Recorder).Add, (*Recorder).List, FilterAction, FilterEntity, Search, CountActions, Latest}
