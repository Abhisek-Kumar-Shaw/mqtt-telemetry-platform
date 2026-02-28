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

// MeterMainHandler processes main meter (m_t: 0) MQTT messages
type MeterMainHandler struct {
	repoMainPhase *repositories.TelemetryMainPhaseRepository
	repoMainTotal *repositories.TelemetryMainTotalRepository
	meterRepo     *repositories.MeterRepository
	logger        logger.Logger
}

// NewMeterMainHandler creates a new main meter handler
func NewMeterMainHandler(
	repoMainPhase *repositories.TelemetryMainPhaseRepository,
	repoMainTotal *repositories.TelemetryMainTotalRepository,
	meterRepo *repositories.MeterRepository,
	logger logger.Logger,
) *MeterMainHandler {
	return &MeterMainHandler{
		repoMainPhase: repoMainPhase,
		repoMainTotal: repoMainTotal,
		meterRepo:     meterRepo,
		logger:        logger,
	}
}

// Handle processes main meter MQTT message
func (h *MeterMainHandler) Handle(ctx context.Context, gatewayID string, payload []byte) error {
	var p payloads.MeterPayloadMain

	if err := json.Unmarshal(payload, &p); err != nil {
		h.logger.WithError(err).Errorf("Failed to parse main meter JSON")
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
		h.logger.Warnf("Main meter MeterCode has unexpected type: %T", v)
		return fmt.Errorf("invalid MeterCode type: %T", v)
	}

	if meterCode == "" {
		h.logger.Warnf("Main meter missing MeterCode")
		return fmt.Errorf("missing MeterCode")
	}

	h.logger.Debugf("Processing main meter: code=%s", meterCode)

	// ========================================
	//  Get meter hierarchy
	// ========================================
	hierarchy, err := h.meterRepo.GetHierarchyByMeterCode(ctx, meterCode)
	if err != nil {
		h.logger.WithError(err).Errorf("Meter hierarchy not found: %s", meterCode)
		return err
	}

	if hierarchy.MeterType != 0 {
		h.logger.Warnf("Meter %s is not main meter (type=%d). Skipping. Use appropriate handler for type=%d",
			meterCode, hierarchy.MeterType, hierarchy.MeterType)
		return fmt.Errorf("meter type mismatch: expected main meter (0), got type %d", hierarchy.MeterType)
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
	phases := map[string]payloads.PhaseDataMain{
		"L1": p.MeterData.L1,
		"L2": p.MeterData.L2,
		"L3": p.MeterData.L3,
	}

	for phaseName, phaseData := range phases {
		phaseTelemetry := &stored.TelemetryMainPhase{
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

		if err := h.repoMainPhase.Insert(ctx, phaseTelemetry); err != nil {
			h.logger.WithError(err).Errorf("Failed to insert phase %s data", phaseName)
			return err
		}

		h.logger.Debugf("✓ Inserted phase %s telemetry", phaseName)
	}

	// ========================================
	// Insert total/aggregate data
	// ========================================
	totalTelemetry := &stored.TelemetryMainTotal{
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

	if err := h.repoMainTotal.Insert(ctx, totalTelemetry); err != nil {
		h.logger.WithError(err).Errorf("Failed to insert main total data")
		return err
	}

	h.logger.Debugf("✓ Inserted total telemetry")

	h.logger.Infof("✓ Processed main meter: code=%s, meter_id=%d, phases=3, location=%d, org=%d",
		meterCode, hierarchy.MeterID, hierarchy.LocationID, hierarchy.OrganizationID)

	return nil
}
