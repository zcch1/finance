package business

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/spikycham/finance/network"
)

type Handler struct {
	s *Service
}

type CreateItemRequest struct {
	UserID uuid.UUID `json:"user_id" validate:"required"`
	Type   string    `json:"type" validate:"required,oneof=food utility transport treatment shopping entertainment rent investment others income"`
	Amount float64   `json:"amount" validate:"required,gt=0"`
	Note   string    `json:"note" validate:"max=100"`
}

func NewHandler(s *Service) *Handler {
	return &Handler{s: s}
}

var validate = validator.New()

func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) {
	body, err := network.ReadBody[CreateItemRequest](r)
	if err != nil {
		network.ResponseError(w, http.StatusBadRequest, network.ErrInvalidJSON.Error())
		return
	}

	if err := validate.Struct(body); err != nil {
		network.ResponseError(w, http.StatusBadRequest, network.ErrMissingFields.Error())
		return
	}

	if err := h.s.CreateRecordItem(r.Context(), &Item{
		ID:        0,
		UserID:    body.UserID,
		Type:      body.Type,
		Amount:    body.Amount,
		Note:      body.Note,
		CreatedAt: time.Now().Unix(),
	}); err != nil {
		network.ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}

	network.ResponseMessage(w, http.StatusCreated, "Success to Create A New Financial Record!")
}

func (h *Handler) GetTotalAmount(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userID"))
	if err != nil {
		network.ResponseError(w, http.StatusBadRequest, "invalid parameter userID")
		return
	}

	total, err := h.s.GetTotalAmount(r.Context(), userID)
	if err != nil {
		network.ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if total == 0 {
		total = 0
	}

	network.ResponseText(w, http.StatusOK, strconv.FormatFloat(total, 'f', 2, 64))
}

func (h *Handler) GetYearlyMonthlyExpenses(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userID"))
	if err != nil {
		network.ResponseError(w, http.StatusBadRequest, "invalid parameter userID")
		return
	}

	year, err := strconv.Atoi(r.PathValue("year"))
	if err != nil {
		network.ResponseError(w, http.StatusBadRequest, "invalid parameter year")
		return
	}

	totals, err := h.s.GetMonthlyExpenseTotals(r.Context(), userID, year)
	if err != nil {
		network.ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var b strings.Builder
	b.WriteByte('[')
	for i, total := range totals {
		if i > 0 {
			b.WriteString(", ")
		}
		if total == 0 {
			total = 0
		}
		b.WriteString(strconv.FormatFloat(total, 'f', 2, 64))
	}
	b.WriteByte(']')

	network.ResponseRawJSON(w, http.StatusOK, []byte(b.String()))
}

func (h *Handler) GetDailyItems(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userID"))
	if err != nil {
		network.ResponseError(w, http.StatusBadRequest, "invalid parameter userID")
		return
	}

	year, err := strconv.Atoi(r.PathValue("year"))
	if err != nil {
		network.ResponseError(w, http.StatusBadRequest, "invalid parameter year")
		return
	}

	month, err := strconv.Atoi(r.PathValue("month"))
	if err != nil || month < 0 || month > 11 {
		network.ResponseError(w, http.StatusBadRequest, "invalid parameter month")
		return
	}

	items, err := h.s.GetDailyItems(r.Context(), userID, year, month)
	if err != nil {
		network.ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}

	body, err := json.Marshal(items)
	if err != nil {
		network.ResponseError(w, http.StatusInternalServerError, network.ErrInternal.Error())
		return
	}

	network.ResponseRawJSON(w, http.StatusOK, body)
}

type RequestValidatePin struct {
	Pin string `json:"pin" validate:"required"`
}

func (h *Handler) ValidatePin(w http.ResponseWriter, r *http.Request) {
	body, err := network.ReadBody[RequestValidatePin](r)
	if err != nil {
		network.ResponseError(w, http.StatusBadRequest, network.ErrInvalidJSON.Error())
		return
	}

	if err := validate.Struct(body); err != nil {
		network.ResponseError(w, http.StatusBadRequest, network.ErrMissingFields.Error())
		return
	}

	pin := os.Getenv("PIN")
	if body.Pin != pin {
		network.ResponseError(w, http.StatusUnauthorized, "Invalid PIN")
		return

	}

	network.ResponseMessage(w, http.StatusOK, "User validated!")
}
