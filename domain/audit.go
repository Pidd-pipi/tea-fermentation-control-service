package domain

import (
	"time"
)

// AuditLog 操作审计日志：投料、取样、联动、报废等关键操作全部留痕。
// 记录来源（handler/service）、操作人、请求 trace id 与详情。
type AuditLog struct {
	ID        string    `json:"id"`
	Action    string    `json:"action"` // 如 batch.input / batch.sample / device.linkage
	Entity    string    `json:"entity"` // 如 batch / sample / device / alert
	EntityID  string    `json:"entityId"`
	Operator  string    `json:"operator"`
	Detail    string    `json:"detail"`
	RequestID string    `json:"requestId"`
	Source    string    `json:"source"` // handler / service / middleware
	CreatedAt time.Time `json:"createdAt"`
}

// 常用审计动作常量（前后端保持一致，见 README 对照表）。
const (
	ActionBatchInput      = "batch.input"
	ActionBatchStart      = "batch.start"
	ActionBatchComplete   = "batch.complete"
	ActionBatchDispose    = "batch.dispose"
	ActionReadingSubmit   = "reading.submit"
	ActionSampleRecord    = "sample.record"
	ActionDeviceLinkage   = "device.linkage"
	ActionDeviceFault     = "device.fault"
	ActionDeviceRecover   = "device.recover"
	ActionAlertGenerate   = "alert.generate"
	ActionAlertResolve    = "alert.resolve"
	ActionCurveCreate     = "curve.create"
	ActionCurveUpdate     = "curve.update"
	ActionCurveDelete     = "curve.delete"
	ActionHTTPRequest     = "http.request"
	ActionSamplingSuggest = "batch.sampling_suggest"
)

// NewAuditLog 构造审计日志。
func NewAuditLog(action, entity, entityID, operator, detail, requestID, source string, now time.Time) *AuditLog {
	return &AuditLog{
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		Operator:  operator,
		Detail:    detail,
		RequestID: requestID,
		Source:    source,
		CreatedAt: time.Now().UTC(),
	}
}
