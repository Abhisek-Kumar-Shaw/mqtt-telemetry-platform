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

	ts := utils.Int64FromInterface(p.Timestamp)
	if ts == 0 {
		h.logger.Warnf("Unexpected timestamp value for Schneider meter: %v", p.Timestamp)
	}

	// ========================================
	// Insert per-phase data (L1, L2, L3)
	// ========================================
	phaseRows := []*stored.TelemetrySchneiderPhase{
		{
			Time:           ts,
			MeterID:        hierarchy.MeterID,
			GatewayID:      hierarchy.GatewayID,
			LocationID:     hierarchy.LocationID,
			StateID:        hierarchy.StateID,
			OrganizationID: hierarchy.OrganizationID,
			Phase:          "L1",
			Voltage:        utils.ParseFloat(p.MeterData.L1.Voltage),
			Current:        utils.ParseFloat(p.MeterData.L1.Current),
			ActivePower:    utils.ParseFloat(p.MeterData.L1.ActivePower),
			PowerFactor:    utils.ParseFloat(p.MeterData.L1.PowerFactor),
			ApparentPower:  utils.ParseFloat(p.MeterData.L1.ApparentPower),
		},
		{
			Time:           ts,
			MeterID:        hierarchy.MeterID,
			GatewayID:      hierarchy.GatewayID,
			LocationID:     hierarchy.LocationID,
			StateID:        hierarchy.StateID,
			OrganizationID: hierarchy.OrganizationID,
			Phase:          "L2",
			Voltage:        utils.ParseFloat(p.MeterData.L2.Voltage),
			Current:        utils.ParseFloat(p.MeterData.L2.Current),
			ActivePower:    utils.ParseFloat(p.MeterData.L2.ActivePower),
			PowerFactor:    utils.ParseFloat(p.MeterData.L2.PowerFactor),
			ApparentPower:  utils.ParseFloat(p.MeterData.L2.ApparentPower),
		},
		{
			Time:           ts,
			MeterID:        hierarchy.MeterID,
			GatewayID:      hierarchy.GatewayID,
			LocationID:     hierarchy.LocationID,
			StateID:        hierarchy.StateID,
			OrganizationID: hierarchy.OrganizationID,
			Phase:          "L3",
			Voltage:        utils.ParseFloat(p.MeterData.L3.Voltage),
			Current:        utils.ParseFloat(p.MeterData.L3.Current),
			ActivePower:    utils.ParseFloat(p.MeterData.L3.ActivePower),
			PowerFactor:    utils.ParseFloat(p.MeterData.L3.PowerFactor),
			ApparentPower:  utils.ParseFloat(p.MeterData.L3.ApparentPower),
		},
	}

	if err := h.repoSchneiderPhase.InsertMany(ctx, phaseRows); err != nil {
		h.logger.WithError(err).Errorf("Failed to insert Schneider phase data")
		return err
	}

	storedPhases := len(phaseRows)
	h.logger.Debugf("✓ Inserted %d Schneider phase rows", storedPhases)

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

	totalStatus, err := h.repoSchneiderTotal.Insert(ctx, totalTelemetry)
	if err != nil {
		h.logger.WithError(err).Errorf("Failed to insert Schneider total data")
		return err
	}

	if totalStatus != repositories.TelemetryStored {
		h.logger.Infof("Skipping %s Schneider total telemetry: meter_code=%s, timestamp=%d",
			totalStatus, meterCode, ts)
		return nil
	}

	h.logger.Debugf("✓ Inserted total telemetry")

	h.logger.Infof("✓ Processed Schneider meter: code=%s, meter_id=%d, stored_phases=%d, location=%d, org=%d",
		meterCode, hierarchy.MeterID, storedPhases, hierarchy.LocationID, hierarchy.OrganizationID)

	return nil
}
