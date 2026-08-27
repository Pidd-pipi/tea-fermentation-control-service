package httpapi

import (
	"net/http"

	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/service"
)

// CurveHandler 工艺曲线 REST API。
type CurveHandler struct {
	svc *service.Services
}

// List 曲线列表：GET /api/curves?limit=&offset=。
func (h *CurveHandler) List(w http.ResponseWriter, r *http.Request) {
	page, err := parsePagination(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	list, err := h.svc.Curves.ListCurves(r.Context())
	if err != nil {
		writeError(w, r, err)
		return
	}
	items, total := slicePage(list, page)
	writeList(w, r, items, total, page)
}

// Get 单条曲线：GET /api/curves/{id}。
func (h *CurveHandler) Get(w http.ResponseWriter, r *http.Request) {
	c, err := h.svc.Curves.GetCurve(r.Context(), pathID(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeOK(w, r, c)
}

// Create 创建曲线：POST /api/curves。
func (h *CurveHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in service.SaveCurveInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	c, err := h.svc.Curves.CreateCurve(r.Context(), in, operator(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeCreated(w, r, c)
}

// Update 更新曲线：PUT /api/curves/{id}。
func (h *CurveHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	if id == "" {
		writeError(w, r, domain.NewError(domain.ErrCodeValidation, "缺少曲线 id"))
		return
	}
	var in service.SaveCurveInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	c, err := h.svc.Curves.UpdateCurve(r.Context(), id, in, operator(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeOK(w, r, c)
}

// Delete 删除曲线：DELETE /api/curves/{id}。
func (h *CurveHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	if id == "" {
		writeError(w, r, domain.NewError(domain.ErrCodeValidation, "缺少曲线 id"))
		return
	}
	if err := h.svc.Curves.DeleteCurve(r.Context(), id, operator(r)); err != nil {
		writeError(w, r, err)
		return
	}
	writeOK(w, r, map[string]string{"deleted": id})
}
