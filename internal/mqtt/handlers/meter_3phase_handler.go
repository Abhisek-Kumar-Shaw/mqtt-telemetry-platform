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

// Meter3PhaseHandler processes three-phase meter MQTT messages
type Meter3PhaseHandler struct {
	repo3PhasePhase *repositories.Telemetry3PhasePhaseRepository
	repo3PhaseTotal *repositories.Telemetry3PhaseTotalRepository
	meterRepo       *repositories.MeterRepository
	gatewayRepo     *repositories.GatewayRepository
	locationRepo    *repositories.LocationRepository
	stateRepo       *repositories.StateRepository
	logger          logger.Logger
}

// NewMeter3PhaseHandler creates a new three-phase meter handler
func NewMeter3PhaseHandler(
	repo3PhasePhase *repositories.Telemetry3PhasePhaseRepository,
	repo3PhaseTotal *repositories.Telemetry3PhaseTotalRepository,
	meterRepo *repositories.MeterRepository,
	gatewayRepo *repositories.GatewayRepository,
	locationRepo *repositories.LocationRepository,
	stateRepo *repositories.StateRepository,
	logger logger.Logger,
) *Meter3PhaseHandler {
	return &Meter3PhaseHandler{
		repo3PhasePhase: repo3PhasePhase,
		repo3PhaseTotal: repo3PhaseTotal,
		meterRepo:       meterRepo,
		gatewayRepo:     gatewayRepo,
		locationRepo:    locationRepo,
		stateRepo:       stateRepo,
		logger:          logger,
	}
}

// Handle processes three-phase meter MQTT message
func (h *Meter3PhaseHandler) Handle(ctx context.Context, gatewayID string, payload []byte) error {
	var p payloads.MeterPayload3Phase

	if err := json.Unmarshal(payload, &p); err != nil {
		h.logger.WithError(err).Errorf("Failed to parse three-phase meter JSON")
		return fmt.Errorf("parse error: %w", err)
	}

	// Extract meter ID
	meterID := utils.Int64FromInterface(p.MeterID)
	if meterID == 0 {
		h.logger.Warnf("Three-phase meter missing valid MeterID")
		return fmt.Errorf("missing valid MeterID")
	}

	h.logger.Debugf("Processing three-phase meter: meter_id=%d", meterID)

	// ========================================
	// Get hierarchy from database
	// ========================================
	// meter, err := h.meterRepo.GetByID(ctx, meterID)
	// if err != nil {
	// 	h.logger.WithError(err).Errorf("Failed to fetch meter %d", meterID)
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
	ts := utils.UnixToTimestampTZ(p.Timestamp)

	// ========================================
	// Insert per-phase data (L1, L2, L3)
	// ========================================
	phases := map[string]payloads.PhaseData{
		"L1": p.MeterData.L1,
		"L2": p.MeterData.L2,
		"L3": p.MeterData.L3,
	}

	for phaseName, phaseData := range phases {
		phaseTelemetry := &stored.Telemetry3PhasePhase{
			Time:           ts,
			MeterID:        meterID,
			GatewayID:      gatewayID,
			LocationID:     locationID,
			StateID:        stateID,
			OrganizationID: organizationID,
			Phase:          phaseName,
			Voltage:        utils.ParseFloat(phaseData.Voltage),
			Current:        utils.ParseFloat(phaseData.Current),
			PowerFactor:    utils.ParseFloat(phaseData.PowerFactor),
			ActivePower:    utils.ParseFloat(phaseData.KW),
			ApparentPower:  utils.ParseFloat(phaseData.KVA),
		}

		if err := h.repo3PhasePhase.Insert(ctx, phaseTelemetry); err != nil {
			h.logger.WithError(err).Errorf("Failed to insert phase %s data", phaseName)
			return err
		}
	}

	// ========================================
	// Insert total/aggregate data
	// ========================================
	totalTelemetry := &stored.Telemetry3PhaseTotal{
		Time:           ts,
		MeterID:        meterID,
		GatewayID:      gatewayID,
		LocationID:     locationID,
		StateID:        stateID,
		OrganizationID: organizationID,
		AvgVoltage:     utils.ParseFloat(p.MeterData.Total.AvgVoltage),
		AvgCurrent:     utils.ParseFloat(p.MeterData.Total.AvgCurrent),
		AvgPowerFactor: utils.ParseFloat(p.MeterData.Total.AvgPowerFactor),
		Frequency:      utils.ParseFloat(p.MeterData.Total.Frequency),
		EnergyKWH:      utils.ParseFloat(p.MeterData.Total.KWH),
		EnergyKVAH:     utils.ParseFloat(p.MeterData.Total.KVAH),
		DemandActive:   utils.ParseFloat(p.MeterData.DemandActive),
		DemandReactive: utils.ParseFloat(p.MeterData.DemandReactive),
		DemandApparent: utils.ParseFloat(p.MeterData.DemandApparent),
	}

	if err := h.repo3PhaseTotal.Insert(ctx, totalTelemetry); err != nil {
		h.logger.WithError(err).Errorf("Failed to insert three-phase total data")
		return err
	}

	h.logger.Infof("✓ Processed three-phase meter: meter_id=%d, phases=3, org_id=%d",
		meterID, organizationID)

	return nil
}
