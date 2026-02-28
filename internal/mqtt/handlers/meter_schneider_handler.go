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

// MeterSchneiderHandler processes Schneider meter (m_t: 2) MQTT messages
type MeterSchneiderHandler struct {
	repoSchneiderPhase *repositories.TelemetrySchneiderPhaseRepository
	repoSchneiderTotal *repositories.TelemetrySchneiderTotalRepository
	meterRepo          *repositories.MeterRepository
	logger             logger.Logger
}

// NewMeterSchneiderHandler creates a new Schneider meter handler
func NewMeterSchneiderHandler(
	repoSchneiderPhase *repositories.TelemetrySchneiderPhaseRepository,
	repoSchneiderTotal *repositories.TelemetrySchneiderTotalRepository,
	meterRepo *repositories.MeterRepository,
	logger logger.Logger,
) *MeterSchneiderHandler {
	return &MeterSchneiderHandler{
		repoSchneiderPhase: repoSchneiderPhase,
		repoSchneiderTotal: repoSchneiderTotal,
		meterRepo:          meterRepo,
		logger:             logger,
	}
}

// Handle processes Schneider meter MQTT message
func (h *MeterSchneiderHandler) Handle(ctx context.Context, gatewayID string, payload []byte) error {
	var p payloads.MeterPayloadSchneider

	if err := json.Unmarshal(payload, &p); err != nil {
		h.logger.WithError(err).Errorf("Failed to parse Schneider meter JSON")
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
		h.logger.Warnf("Schneider meter MeterCode has unexpected type: %T", v)
		return fmt.Errorf("invalid MeterCode type: %T", v)
	}

	if meterCode == "" {
		h.logger.Warnf("Schneider meter missing MeterCode")
		return fmt.Errorf("missing MeterCode")
	}

	h.logger.Debugf("Processing Schneider meter: code=%s", meterCode)

	// ========================================
	//  Get meter hierarchy
	// ========================================
	hierarchy, err := h.meterRepo.GetHierarchyByMeterCode(ctx, meterCode)
	if err != nil {
		h.logger.WithError(err).Errorf("Meter hierarchy not found: %s", meterCode)
		return err
	}

	if hierarchy.MeterType != 2 {
		h.logger.Warnf("Meter %s is not Schneider meter (type=%d). Skipping. Use appropriate handler for type=%d",
			meterCode, hierarchy.MeterType, hierarchy.MeterType)
		return fmt.Errorf("meter type mismatch: expected Schneider meter (2), got type %d", hierarchy.MeterType)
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
	phases := map[string]payloads.PhaseDataSchneider{
		"L1": p.MeterData.L1,
		"L2": p.MeterData.L2,
		"L3": p.MeterData.L3,
	}

	for phaseName, phaseData := range phases {
		phaseTelemetry := &stored.TelemetrySchneiderPhase{
			Time:           ts,
			MeterID:        hierarchy.MeterID,
			GatewayID:      hierarchy.GatewayID,
			LocationID:     hierarchy.LocationID,
			StateID:        hierarchy.StateID,
			OrganizationID: hierarchy.OrganizationID,
			Phase:          phaseName,
			Voltage:        utils.ParseFloat(phaseData.Voltage),
			Current:        utils.ParseFloat(phaseData.Current),
			ActivePower:    utils.ParseFloat(phaseData.ActivePower),
			PowerFactor:    utils.ParseFloat(phaseData.PowerFactor),
			ApparentPower:  utils.ParseFloat(phaseData.ApparentPower),
		}

		if err := h.repoSchneiderPhase.Insert(ctx, phaseTelemetry); err != nil {
			h.logger.WithError(err).Errorf("Failed to insert phase %s data", phaseName)
			return err
		}

		h.logger.Debugf("✓ Inserted phase %s telemetry", phaseName)
	}

	// ========================================
	// Insert total/aggregate data
	// ========================================
	totalTelemetry := &stored.TelemetrySchneiderTotal{
		Time:           ts,
		MeterID:        hierarchy.MeterID,
		GatewayID:      hierarchy.GatewayID,
		LocationID:     hierarchy.LocationID,
		StateID:        hierarchy.StateID,
		OrganizationID: hierarchy.OrganizationID,
		AvgPowerFactor: utils.ParseFloat(p.MeterData.Total.AvgPowerFactor),
		EnergyKWH:      utils.ParseFloat(p.MeterData.Total.KWH),
		EnergyKVAH:     utils.ParseFloat(p.MeterData.Total.KVAH),
	}

	if err := h.repoSchneiderTotal.Insert(ctx, totalTelemetry); err != nil {
		h.logger.WithError(err).Errorf("Failed to insert Schneider total data")
		return err
	}

	h.logger.Debugf("✓ Inserted total telemetry")

	h.logger.Infof("✓ Processed Schneider meter: code=%s, meter_id=%d, phases=3, location=%d, org=%d",
		meterCode, hierarchy.MeterID, hierarchy.LocationID, hierarchy.OrganizationID)

	return nil
}
