package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	"github.com/toddllm/rabbit-trading-service/internal/database"
)

type Handler struct {
	db     *database.DB
	nats   *nats.Conn
	logger *zap.SugaredLogger
}

func New(db *database.DB, nc *nats.Conn, logger *zap.SugaredLogger) *Handler {
	return &Handler{db: db, nats: nc, logger: logger}
}

func (h *Handler) ListTrades(c *gin.Context) {
	playerID := c.Query("player_id")
	trades, err := h.db.ListTrades(c.Request.Context(), playerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list trades"})
		return
	}
	c.JSON(http.StatusOK, trades)
}

func (h *Handler) CreateTrade(c *gin.Context) {
	var req struct {
		SellerID string `json:"seller_id"`
		BuyerID  string `json:"buyer_id"`
		ItemID   string `json:"item_id"`
		Quantity int    `json:"quantity"`
		Price    int    `json:"price"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trade, err := h.db.CreateTrade(c.Request.Context(), req.SellerID, req.BuyerID, req.ItemID, req.Quantity, req.Price)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create trade"})
		return
	}

	// Publish event
	h.publishEvent("trading.offer-created", trade)

	c.JSON(http.StatusCreated, trade)
}

func (h *Handler) GetTrade(c *gin.Context) {
	tradeID := c.Param("trade_id")
	trade, err := h.db.GetTrade(c.Request.Context(), tradeID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Trade not found"})
		return
	}
	c.JSON(http.StatusOK, trade)
}

func (h *Handler) AcceptTrade(c *gin.Context) {
	tradeID := c.Param("trade_id")
	if err := h.db.UpdateTradeStatus(c.Request.Context(), tradeID, "completed"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to accept trade"})
		return
	}

	trade, _ := h.db.GetTrade(c.Request.Context(), tradeID)
	h.publishEvent("trading.trade-completed", trade)

	c.JSON(http.StatusOK, gin.H{"status": "accepted"})
}

func (h *Handler) CancelTrade(c *gin.Context) {
	tradeID := c.Param("trade_id")
	if err := h.db.UpdateTradeStatus(c.Request.Context(), tradeID, "cancelled"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to cancel trade"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "cancelled"})
}

func (h *Handler) GetMarketplace(c *gin.Context) {
	c.JSON(http.StatusOK, []gin.H{})
}

func (h *Handler) ListItem(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "listed"})
}

func (h *Handler) publishEvent(eventType string, data interface{}) {
	event := map[string]interface{}{
		"event_type": eventType,
		"timestamp":  time.Now().UnixMilli(),
		"data":       data,
	}
	payload, _ := json.Marshal(event)
	h.nats.Publish(eventType, payload)
}
