package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/climatenextgen/POC_code/internal/database/repositories"
	"github.com/climatenextgen/POC_code/internal/models/devices"
	"github.com/climatenextgen/POC_code/internal/models/telemetry/payloads"
	"github.com/climatenextgen/POC_code/internal/models/telemetry/stored"
	"github.com/climatenextgen/POC_code/internal/utils"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

// GatewayHandler processes gateway telemetry (which includes optimizer data)
type GatewayHandler struct {
	telemetryGWRepo  *repositories.TelemetryGatewayRepository
	telemetryOptRepo *repositories.TelemetryOptimizerRepository
	optimizerRepo    *repositories.OptimizerRepository
	gatewayRepo      *repositories.GatewayRepository
	logger           logger.Logger
}

// NewGatewayHandler creates a new gateway handler
func NewGatewayHandler(
	telemetryGWRepo *repositories.TelemetryGatewayRepository,
	telemetryOptRepo *repositories.TelemetryOptimizerRepository,
	optimizerRepo *repositories.OptimizerRepository,
	gatewayRepo *repositories.GatewayRepository,
	logger logger.Logger,
) *GatewayHandler {
	return &GatewayHandler{
		telemetryGWRepo:  telemetryGWRepo,
		telemetryOptRepo: telemetryOptRepo,
		optimizerRepo:    optimizerRepo,
		gatewayRepo:      gatewayRepo,
		logger:           logger,
	}
}

// Handle processes gateway telemetry with multiple optimizer data
func (h *GatewayHandler) Handle(ctx context.Context, gatewayCode string, payload []byte) error {
	var p payloads.GatewayPayload

	if err := json.Unmarshal(payload, &p); err != nil {
		h.logger.WithError(err).Errorf("Failed to parse gateway telemetry JSON")
		return fmt.Errorf("parse error: %w", err)
	}

	// Validate required fields
	if p.GatewayCode == "" {
		h.logger.Warnf("Gateway telemetry missing GatewayCode")
		return fmt.Errorf("missing GatewayCode")
	}

	h.logger.Debugf("Processing gateway telemetry: gateway_code=%s, optimizers=%d",
		p.GatewayCode, len(p.OptimizerDetails))

	// ========================================
	// OPTIMIZED: Get gateway hierarchy in ONE query
	// ========================================
	hierarchy, err := h.gatewayRepo.GetHierarchyByGatewayCode(ctx, p.GatewayCode)
	if err != nil {
		h.logger.WithError(err).Errorf("Gateway hierarchy not found: %s", p.GatewayCode)
		return err
	}

	h.logger.Infof("Gateway hierarchy found: gateway_code=%s, location=%d, state=%d, org=%d",
		p.GatewayCode, hierarchy.LocationID, hierarchy.StateID, hierarchy.OrganizationID)

	ts := utils.Int64FromInterface(p.TimeStamp)
	if ts == 0 {
		h.logger.Warnf("Unexpected gateway timestamp value: %v", p.TimeStamp)
	}

	// ========================================
	// Insert Gateway Telemetry
	// ========================================
	gatewayTelemetry := &stored.TelemetryGateway{
		Time:             ts,
		GatewayID:        p.GatewayCode,
		LocationID:       hierarchy.LocationID,
		StateID:          hierarchy.StateID,
		OrganizationID:   hierarchy.OrganizationID,
		KVAH:             utils.ParseFloat(p.KVAH),
		KWH:              utils.ParseFloat(p.KWH),
		PowerFactor:      utils.ParseFloat(p.PF),
		Ph1Voltage:       utils.ParseFloat(p.Phases["Ph1"].Voltage),
		Ph1Current:       utils.ParseFloat(p.Phases["Ph1"].Current),
		Ph1ActivePower:   utils.ParseFloat(p.Phases["Ph1"].ActivePower),
		Ph1ApparentPower: utils.ParseFloat(p.Phases["Ph1"].ApparentPower),
		Ph1PowerFactor:   utils.ParseFloat(p.Phases["Ph1"].PowerFactor),
		Ph2Voltage:       utils.ParseFloat(p.Phases["Ph2"].Voltage),
		Ph2Current:       utils.ParseFloat(p.Phases["Ph2"].Current),
		Ph2ActivePower:   utils.ParseFloat(p.Phases["Ph2"].ActivePower),
		Ph2ApparentPower: utils.ParseFloat(p.Phases["Ph2"].ApparentPower),
		Ph2PowerFactor:   utils.ParseFloat(p.Phases["Ph2"].PowerFactor),
		Ph3Voltage:       utils.ParseFloat(p.Phases["Ph3"].Voltage),
		Ph3Current:       utils.ParseFloat(p.Phases["Ph3"].Current),
		Ph3ActivePower:   utils.ParseFloat(p.Phases["Ph3"].ActivePower),
		Ph3ApparentPower: utils.ParseFloat(p.Phases["Ph3"].ApparentPower),
		Ph3PowerFactor:   utils.ParseFloat(p.Phases["Ph3"].PowerFactor),
	}

	if err := h.telemetryGWRepo.Insert(ctx, gatewayTelemetry); err != nil {
		h.logger.WithError(err).Errorf("Failed to insert gateway telemetry")
		return err
	}

	h.logger.Debugf("✓ Inserted gateway telemetry")

	// ========================================
	// Insert Optimizer Telemetry
	// (Multiple optimizers in one packet)
	// ========================================
	optimizers := make([]*devices.Optimizer, 0, len(p.OptimizerDetails))
	optimizerTelemetryRows := make([]*stored.TelemetryOptimizer, 0, len(p.OptimizerDetails))

	for idx := range p.OptimizerDetails {
		od := &p.OptimizerDetails[idx]

		if od.OptimizerID == "" {
			h.logger.Warnf("Optimizer missing OptimizerID, skipping")
			continue
		}

		h.logger.Debugf("Processing optimizer: %s", od.OptimizerID)

		optimizerTS := utils.Int64FromInterface(od.TimeStamp)
		if optimizerTS == 0 {
			h.logger.Warnf("Unexpected optimizer timestamp value: optimizer_id=%s timestamp=%v", od.OptimizerID, od.TimeStamp)
		}

		// Upsert optimizer master record
		optimizer := &devices.Optimizer{
			OptimizerID:     od.OptimizerID,
			GatewayID:       p.GatewayCode,
			FirmwareVersion: od.FirmwareVersion,
			Status:          "active",
		}
		optimizers = append(optimizers, optimizer)

		// Insert optimizer telemetry
		optimizerTelemetry := &stored.TelemetryOptimizer{
			Time:            optimizerTS,
			OptimizerID:     od.OptimizerID,
			GatewayID:       p.GatewayCode,
			LocationID:      hierarchy.LocationID,
			StateID:         hierarchy.StateID,
			OrganizationID:  hierarchy.OrganizationID,
			RoomTemperature: utils.ParseFloat(od.RoomTemperature),
			RoomTempVoltage: utils.ParseFloat(od.RoomTempVoltage),
			CoilTemperature: utils.ParseFloat(od.CoilTemperature),
			CoilTempVoltage: utils.ParseFloat(od.CoilTempVoltage),
			Humidity:        utils.ParseFloat(od.Humidity),
			AcStatus:        od.AcStatus,
			OptimizerMode:   od.OptimizerMode,
			CompStatus:      od.CompStatus,
		}
		optimizerTelemetryRows = append(optimizerTelemetryRows, optimizerTelemetry)
	}

	if err := h.optimizerRepo.UpsertMany(ctx, optimizers); err != nil {
		h.logger.WithError(err).Warnf("Batch optimizer upsert failed, falling back to row-by-row upserts")
		for _, optimizer := range optimizers {
			if err := h.optimizerRepo.Upsert(ctx, optimizer); err != nil {
				h.logger.WithError(err).Warnf("Failed to upsert optimizer %s", optimizer.OptimizerID)
			}
		}
	}

	if err := h.telemetryOptRepo.InsertMany(ctx, optimizerTelemetryRows); err != nil {
		h.logger.WithError(err).Warnf("Batch optimizer telemetry insert failed, falling back to row-by-row inserts")
		for _, row := range optimizerTelemetryRows {
			if err := h.telemetryOptRepo.Insert(ctx, row); err != nil {
				h.logger.WithError(err).Errorf("Failed to insert optimizer telemetry for %s", row.OptimizerID)
				return err
			}
		}
	}

	h.logger.Infof(" Processed gateway telemetry: gateway_code=%s, optimizers=%d",
		p.GatewayCode, len(p.OptimizerDetails))

	return nil
}
