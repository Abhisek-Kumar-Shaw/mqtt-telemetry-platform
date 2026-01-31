package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/climatenextgen/POC_code/internal/database/repositories"
	"github.com/climatenextgen/POC_code/internal/models/telemetry/payloads"
	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/climatenextgen/POC_code/internal/utils"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

// Meter1PhaseHandler processes single-phase meter MQTT messages
type Meter1PhaseHandler struct {
	repo1Phase   *repositories.Telemetry1PhaseRepository
	meterRepo    *repositories.MeterRepository
	gatewayRepo  *repositories.GatewayRepository
	locationRepo *repositories.LocationRepository
	stateRepo    *repositories.StateRepository
	logger       logger.Logger
}

// NewMeter1PhaseHandler creates a new single-phase meter handler
func NewMeter1PhaseHandler(
	repo1Phase *repositories.Telemetry1PhaseRepository,
	meterRepo *repositories.MeterRepository,
	gatewayRepo *repositories.GatewayRepository,
	locationRepo *repositories.LocationRepository,
	stateRepo *repositories.StateRepository,
	logger logger.Logger,
) *Meter1PhaseHandler {
	return &Meter1PhaseHandler{
		repo1Phase:   repo1Phase,
		meterRepo:    meterRepo,
		gatewayRepo:  gatewayRepo,
		locationRepo: locationRepo,
		stateRepo:    stateRepo,
		logger:       logger,
	}
}

// Handle processes single-phase meter MQTT message
func (h *Meter1PhaseHandler) Handle(ctx context.Context, gatewayID string, payload []byte) error {
	var p payloads.MeterPayload1Phase

	// Unmarshal JSON
	if err := json.Unmarshal(payload, &p); err != nil {
		h.logger.WithError(err).Errorf("Failed to parse single-phase meter JSON")
		return fmt.Errorf("parse error: %w", err)
	}

	// Extract meter ID (handle interface{})
	meterID := utils.Int64FromInterface(p.MeterID)
	if meterID == 0 {
		h.logger.Warnf("Single-phase meter missing valid MeterID")
		return fmt.Errorf("missing valid MeterID")
	}

	h.logger.Debugf("Processing single-phase meter:  meter_id=%d", meterID)

	// ========================================
	// Get hierarchy from database
	// ========================================
	// meter, err := h.meterRepo.GetByID(ctx, meterID)
	// if err != nil {
	// 	h.logger. WithError(err).Errorf("Failed to fetch meter %d", meterID)
	// 	return err
	// }

	// gatewayID := meter.GatewayID

	gateway, err := h.gatewayRepo.GetByID(ctx, gatewayID)
	if err != nil {
		h.logger.WithError(err).Errorf("Failed to fetch gateway %s", gatewayID)
		return err
	}

	locationID := gateway.LocationID

	location, err := h.locationRepo.GetByID(ctx, locationID)
	if err != nil {
		h.logger.WithError(err).Errorf("Failed to fetch location")
		return err
	}

	stateID := location.StateID

	state, err := h.stateRepo.GetByID(ctx, stateID)
	if err != nil {
		h.logger.WithError(err).Errorf("Failed to fetch state")
		return err
	}

	organizationID := state.OrganizationID

	// Convert timestamp
	ts := utils.UnixToTimestampTZ(p.Timestamp)

	// ========================================
	// Build telemetry record
	// ========================================
	telemetry := &stored.Telemetry1Phase{
		Time:           ts,
		MeterID:        meterID,
		GatewayID:      gatewayID,
		LocationID:     locationID,
		StateID:        stateID,
		OrganizationID: organizationID,
		Voltage:        utils.ParseFloat(p.MeterData.Voltage),
		Current:        utils.ParseFloat(p.MeterData.Current),
		PowerFactor:    utils.ParseFloat(p.MeterData.PowerFactor),
		ActivePower:    utils.ParseFloat(p.MeterData.KW),
		ApparentPower:  utils.ParseFloat(p.MeterData.KVA),
		EnergyKWH:      utils.ParseFloat(p.MeterData.KWH),
		EnergyKVAH:     utils.ParseFloat(p.MeterData.KVAH),
		DemandActive:   utils.ParseFloat(p.MeterData.DemandActive),
		DemandReactive: utils.ParseFloat(p.MeterData.DemandReactive),
		DemandApparent: utils.ParseFloat(p.MeterData.DemandApparent),
	}

	// Insert into database
	if err := h.repo1Phase.Insert(ctx, telemetry); err != nil {
		h.logger.WithError(err).Errorf("Failed to insert single-phase meter telemetry")
		return err
	}

	h.logger.Infof("✓ Processed single-phase meter: meter_id=%d, gateway_id=%s, org_id=%d",
		meterID, gatewayID, organizationID)

	return nil
}
