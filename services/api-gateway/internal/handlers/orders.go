package handlers

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/orderly/api-gateway/internal/kafka"
	"github.com/orderly/api-gateway/internal/logger"
	"github.com/orderly/api-gateway/internal/models"
)

var (
	ordersCreatedTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "orders_created_total",
		Help: "Total number of orders successfully accepted.",
	})
	ordersRejectedTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "orders_rejected_total",
		Help: "Total number of order requests rejected due to validation or downstream errors.",
	})
)

func init() {
	prometheus.MustRegister(ordersCreatedTotal, ordersRejectedTotal)
}

// OrderHandler holds dependencies needed to handle order-related requests.
type OrderHandler struct {
	producer       *kafka.Producer
	log            *slog.Logger
	OrderWorkerURL string
	httpClient     *http.Client
}

func NewOrderHandler(producer *kafka.Producer, log *slog.Logger, orderWorkerURL string) *OrderHandler {
	return &OrderHandler{
		producer:       producer,
		log:            log,
		OrderWorkerURL: strings.TrimRight(orderWorkerURL, "/"),
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// CreateOrder handles POST /orders. It validates the request, publishes an
// OrderCreatedEvent to Kafka (with trace context attached), and returns 202
// Accepted — this is an async flow, order-worker does the real processing.
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx, h.log)

	var req models.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ordersRejectedTotal.Inc()
		log.Warn("failed to decode request body", "error", err.Error())
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if problems := req.Validate(); len(problems) > 0 {
		ordersRejectedTotal.Inc()
		log.Info("order rejected: validation failed", "problems", problems)
		writeError(w, http.StatusUnprocessableEntity, strings.Join(problems, "; "))
		return
	}

	orderID := uuid.New().String()
	event := models.OrderCreatedEvent{
		OrderID:    orderID,
		CustomerID: req.CustomerID,
		Item:       req.Item,
		Quantity:   req.Quantity,
		Status:     models.StatusPending,
		CreatedAt:  time.Now().UTC(),
	}

	if err := h.producer.Publish(ctx, orderID, event); err != nil {
		ordersRejectedTotal.Inc()
		log.Error("failed to publish order event", "order_id", orderID, "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to accept order")
		return
	}

	ordersCreatedTotal.Inc()
	log.Info("order accepted", "order_id", orderID, "customer_id", req.CustomerID)

	writeJSON(w, http.StatusAccepted, models.CreateOrderResponse{
		OrderID: orderID,
		Status:  models.StatusPending,
	})
}

// ListOrders handles GET /orders by retrieving all orders from order-worker.
func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	url := h.OrderWorkerURL + "/orders"

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, url, nil)
	if err != nil {
		h.log.Error("failed to create order query request", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to retrieve orders")
		return
	}

	resp, err := h.httpClient.Do(req)
	if err != nil {
		h.log.Error("order-worker request failed", "error", err)
		writeError(w, http.StatusBadGateway, "order service unavailable")
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)

	if _, err := io.Copy(w, resp.Body); err != nil {
		h.log.Error("failed to forward order response", "error", err)
	}
}

// GetOrder handles GET /orders/{id}. api-gateway doesn't own order state —
// order-worker does — so for now this returns a clear "not here" response.
// Once order-worker exposes a query API, this will proxy to it.
// GetOrder handles GET /orders/{id} by retrieving an order from order-worker.
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	url := h.OrderWorkerURL + "/orders/" + orderID

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, url, nil)
	if err != nil {
		h.log.Error("failed to create order query request", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to retrieve order")
		return
	}

	resp, err := h.httpClient.Do(req)
	if err != nil {
		h.log.Error("order-worker request failed", "order_id", orderID, "error", err)
		writeError(w, http.StatusBadGateway, "order service unavailable")
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)

	if _, err := io.Copy(w, resp.Body); err != nil {
		h.log.Error("failed to forward order response", "order_id", orderID, "error", err)
	}
}

// Healthz is a liveness probe: is the process running at all.
func Healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
