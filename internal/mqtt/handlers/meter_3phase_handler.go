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
	logger          logger.Logger
}

// NewMeter3PhaseHandler creates a new three-phase meter handler
func NewMeter3PhaseHandler(
	repo3PhasePhase *repositories.Telemetry3PhasePhaseRepository,
	repo3PhaseTotal *repositories.Telemetry3PhaseTotalRepository,
	meterRepo *repositories.MeterRepository,
	logger logger.Logger,
) *Meter3PhaseHandler {
	return &Meter3PhaseHandler{
		repo3PhasePhase: repo3PhasePhase,
		repo3PhaseTotal: repo3PhaseTotal,
		meterRepo:       meterRepo,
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

	// Extract meter code and convert to string
	var meterCode string
	switch v := p.MeterCode.(type) {
	case string:
		meterCode = v
	case float64:
		meterCode = fmt.Sprintf("%.0f", v)
	default:
		h.logger.Warnf("3-phase meter MeterCode has unexpected type: %T", v)
		return fmt.Errorf("invalid MeterCode type: %T", v)
	}

	if meterCode == "" {
		h.logger.Warnf("Three-phase meter missing MeterCode")
		return fmt.Errorf("missing MeterCode")
	}

	h.logger.Debugf("Processing three-phase meter: code=%s", meterCode)

	// ========================================
	//  OPTIMIZED: Get meter hierarchy in ONE query
	// ========================================
	hierarchy, err := h.meterRepo.GetHierarchyByMeterCode(ctx, meterCode)
	if err != nil {
		h.logger.WithError(err).Errorf("Meter hierarchy not found: %s", meterCode)
		return err
	}

	if hierarchy.MeterType != 3 {
		h.logger.Warnf("Meter %s is not three-phase (type=%d). Skipping. Use appropriate handler for type=%d",
			meterCode, hierarchy.MeterType, hierarchy.MeterType)
		return fmt.Errorf("meter type mismatch: expected 3-phase (3), got type %d", hierarchy.MeterType)
	}

	h.logger.Infof("Meter hierarchy found: meter_code=%s, meter_id=%d, gateway=%s, location=%d, state=%d, org=%d",
		meterCode, hierarchy.MeterID, hierarchy.GatewayID, hierarchy.LocationID, hierarchy.StateID, hierarchy.OrganizationID)

	// Convert timestamp to int64 (Unix seconds)
	var ts int64
	switch v := p.Timestamp.(type) {
	case float64:
		ts = int64(v)
	case int:
		ts = int64(v)
	case int64:
		ts = v
	default:
		h.logger.Warnf("Unexpected timestamp type: %T, using 0", v)
		ts = 0
	}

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
			MeterID:        hierarchy.MeterID,
			GatewayID:      hierarchy.GatewayID,
			LocationID:     hierarchy.LocationID,
			StateID:        hierarchy.StateID,
			OrganizationID: hierarchy.OrganizationID,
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

		h.logger.Debugf("✓ Inserted phase %s telemetry", phaseName)
	}

	// ========================================
	// Insert total/aggregate data
	// ========================================
	totalTelemetry := &stored.Telemetry3PhaseTotal{
		Time:           ts,
		MeterID:        hierarchy.MeterID,
		GatewayID:      hierarchy.GatewayID,
		LocationID:     hierarchy.LocationID,
		StateID:        hierarchy.StateID,
		OrganizationID: hierarchy.OrganizationID,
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

	h.logger.Debugf("✓ Inserted total telemetry")

	h.logger.Infof(" Processed three-phase meter: code=%s, meter_id=%d, phases=3, location=%d, org=%d",
		meterCode, hierarchy.MeterID, hierarchy.LocationID, hierarchy.OrganizationID)

	return nil
}
