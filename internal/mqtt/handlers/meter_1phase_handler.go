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
	repo1Phase *repositories.Telemetry1PhaseRepository
	meterRepo  *repositories.MeterRepository
	logger     logger.Logger
}

// NewMeter1PhaseHandler creates a new single-phase meter handler
func NewMeter1PhaseHandler(
	repo1Phase *repositories.Telemetry1PhaseRepository,
	meterRepo *repositories.MeterRepository,
	logger logger.Logger,
) *Meter1PhaseHandler {
	return &Meter1PhaseHandler{
		repo1Phase: repo1Phase,
		meterRepo:  meterRepo,
		logger:     logger,
	}
}

// Handle processes single-phase meter MQTT message
func (h *Meter1PhaseHandler) Handle(ctx context.Context, gatewayCode string, payload []byte) error {
	var p payloads.MeterPayload1Phase

	// Unmarshal JSON
	if err := json.Unmarshal(payload, &p); err != nil {
		h.logger.WithError(err).Errorf("Failed to parse single-phase meter JSON")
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
		h.logger.Warnf("1-phase meter MeterCode has unexpected type: %T", v)
		return fmt.Errorf("invalid MeterCode type: %T", v)
	}

	if meterCode == "" {
		h.logger.Warnf("Meter missing code")
		return fmt.Errorf("missing meter code")
	}

	h.logger.Infof("Processing single-phase meter: code=%s, gateway=%s", meterCode, gatewayCode)

	//  OPTIMIZED: Single query gets all hierarchy data at once!
	hierarchy, err := h.meterRepo.GetHierarchyByMeterCode(ctx, meterCode)
	if err != nil {
		h.logger.WithError(err).Errorf("Meter hierarchy not found: %s", meterCode)
		return err
	}

	if hierarchy.MeterType != 1 {
		h.logger.Warnf("Meter %s is not single-phase (type=%d). Skipping. Use appropriate handler for type=%d",
			meterCode, hierarchy.MeterType, hierarchy.MeterType)
		return fmt.Errorf("meter type mismatch: expected 1-phase (1), got type %d", hierarchy.MeterType)
	}

	h.logger.Debugf("✓ Meter type validated: meter_code=%s is 1-phase", meterCode)

	h.logger.Infof("Meter hierarchy found: meter_id=%d, gateway=%s, location=%d, state=%d, org=%d",
		hierarchy.MeterID, hierarchy.GatewayID, hierarchy.LocationID, hierarchy.StateID, hierarchy.OrganizationID)

	ts := utils.Int64FromInterface(p.Timestamp)
	if ts == 0 {
		h.logger.Warnf("Unexpected timestamp value for single-phase meter: %v", p.Timestamp)
	}

	// ========================================
	// Build telemetry record
	// ========================================
	telemetry := &stored.Telemetry1Phase{
		Time:           ts,
		MeterID:        hierarchy.MeterID,
		GatewayID:      hierarchy.GatewayID,
		LocationID:     hierarchy.LocationID,
		StateID:        hierarchy.StateID,
		OrganizationID: hierarchy.OrganizationID,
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
	status, err := h.repo1Phase.Insert(ctx, telemetry)
	if err != nil {
		h.logger.WithError(err).Errorf("Failed to insert single-phase meter telemetry")
		return err
	}

	if status != repositories.TelemetryStored {
		h.logger.Infof("Skipping %s single-phase telemetry: meter_code=%s, meter_id=%d, timestamp=%d",
			status, meterCode, hierarchy.MeterID, ts)
		return nil
	}

	h.logger.Infof("Processed single-phase meter: meter_code=%s, meter_id=%d, gateway=%s, org_id=%d",
		meterCode, hierarchy.MeterID, hierarchy.GatewayID, hierarchy.OrganizationID)

	return nil
}
